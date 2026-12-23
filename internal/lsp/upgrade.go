package lsp

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
	"github.com/sourcegraph/jsonrpc2"
)

const upgradeCommand = "gomod.upgradeDependency"
const saveReminder = "请核对并保存 go.mod 和 go.sum，然后运行测试"

var errRejected = errors.New("APPLY_REJECTED")

type upgrade struct {
	id       jsonrpc2.ID
	cancel   context.CancelFunc
	mod, sum document.Snapshot
	key      gocli.Key
	checked  time.Time
	conflict bool
	// Set under the session lock only when the edit is dispatched.
	sent   bool
	plan   gocli.Plan
	synced chan struct{}
}

// A zero generation identifies a saved go.sum that Winc has not opened.
// Its contents are read by the worker from the same input as go get.
func (s *server) upgradeSum(d *openDocument) (document.Snapshot, bool) {
	if s.upgrades == nil || !d.queryable() || d.standalone || !d.fresh(time.Now()) {
		return document.Snapshot{}, false
	}
	mod, key := d.snapshot, d.report.Key
	if mod.Version <= 0 || key.Root != mod.ModuleRoot || !key.HasSum || key.Mod != mod.Digest {
		return document.Snapshot{}, false
	}
	var sum document.Snapshot
	for _, other := range s.docs {
		if other == d || other.snapshot.ModuleRoot != mod.ModuleRoot {
			continue
		}
		if sum.URI != "" || !other.snapshot.IsSum || other.standalone || other.snapshot.Version <= 0 || other.snapshot.Digest != key.Sum {
			return document.Snapshot{}, false
		}
		sum = other.snapshot
	}
	if sum.URI == "" {
		uri, err := url.JoinPath(mod.URI, "..", "go.sum")
		if err != nil {
			return document.Snapshot{}, false
		}
		sum.File = document.File{URI: uri, ModuleRoot: mod.ModuleRoot, IsSum: true}
	}
	return sum, true
}

func (s *server) upgradeAction(d *openDocument, line int) object {
	sum, ok := s.upgradeSum(d)
	if !ok || s.upgrades[d.snapshot.ModuleRoot] != nil {
		return nil
	}
	for i, dep := range d.parsed.Require {
		if dep.Indirect || !d.matches(i) {
			continue
		}
		pos, err := d.snapshot.Position(dep.VersionStart)
		if err != nil || pos.Line != line {
			continue
		}
		r := d.report.Results[i]
		t := target{URI: d.snapshot.URI, Version: d.snapshot.Version, Generation: d.snapshot.Generation,
			SumGeneration: sum.Generation, Path: r.Path, Declared: r.Declared, Candidate: r.Candidate}
		title := "升级到 " + r.Candidate
		return object{"title": title, "kind": "quickfix", "command": object{"title": title, "command": upgradeCommand, "arguments": []target{t}}}
	}
	return nil
}

func (s *server) startUpgrade(session context.Context, c *jsonrpc2.Conn, id jsonrpc2.ID, t target) bool {
	d := s.docs[t.URI]
	sum, ok := s.upgradeSum(d)
	if !ok || t.Pair || d.snapshot.Version != t.Version || d.snapshot.Generation != t.Generation ||
		sum.Generation != t.SumGeneration || s.upgrades[d.snapshot.ModuleRoot] != nil {
		return false
	}
	r, ok := d.upgradeCandidate(t)
	if !ok {
		return false
	}
	// Winc times out workspace commands after 30 seconds. Leave room for
	// the apply acknowledgement and both notifications.
	ctx, cancel := context.WithTimeout(session, 25*time.Second)
	u := &upgrade{
		id: id, cancel: cancel, mod: d.snapshot, sum: sum,
		key: d.report.Key, checked: d.report.CheckedAt, synced: make(chan struct{}, 1),
	}
	s.upgrades[u.mod.ModuleRoot] = u
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		defer cancel()
		err := s.runUpgrade(ctx, c, u, d, r)
		s.mu.Lock()
		delete(s.upgrades, u.mod.ModuleRoot)
		if u.conflict || err == nil && (ctx.Err() != nil || !u.confirmed(s.docs)) {
			err = gocli.ErrDirty
		}
		s.debug("upgrade generation=%d dispatched=%t conflict=%t success=%t", u.mod.Generation, u.sent, u.conflict, err == nil)
		if err == nil {
			s.docs[u.mod.URI].upgraded = r.Path
			s.queueRefresh(session, c)
		}
		stopped := s.shutdown
		s.mu.Unlock()
		if !stopped {
			u.reply(session, c, err)
		}
	}()
	return true
}

// Check workspace membership, both file digests and the Go environment on
// the worker, including after the solver has exited and cleaned up its files.
func (u *upgrade) inputs(roots []string) (gocli.Input, error) {
	for _, doc := range []document.Snapshot{u.mod, u.sum} {
		file, err := document.Resolve(doc.URI, roots)
		if err != nil || file.ModuleRoot != doc.ModuleRoot || file.IsSum != doc.IsSum || file.WorkFile != "" || file.WorkErr != nil {
			return gocli.Input{}, gocli.ErrDirty
		}
	}
	in, err := gocli.Prepare(u.mod)
	if err != nil {
		return gocli.Input{}, err
	}
	if in.Key != u.key {
		return gocli.Input{}, gocli.ErrDirty
	}
	return in, nil
}

func planEdit(doc document.Snapshot, text string) (object, error) {
	// An open, unchanged go.sum still needs a version check.
	edits := []edit{}
	if text != doc.Text() {
		r, err := doc.Range(0, len(doc.Text()))
		if err != nil {
			return nil, gocli.ErrUnsafe
		}
		edits = append(edits, edit{Range: r, NewText: text})
	}
	var version *int32
	if doc.Version > 0 {
		version = &doc.Version
	}
	return object{"textDocument": object{"uri": doc.URI, "version": version}, "edits": edits}, nil
}

func (s *server) runUpgrade(ctx context.Context, c *jsonrpc2.Conn, u *upgrade, d *openDocument, r update.Result) error {
	in, err := u.inputs(s.roots)
	if err != nil {
		return err
	}
	work, stop := context.WithTimeout(ctx, 20*time.Second)
	plan, err := s.checker.Plan(work, in, d.parsed, r)
	if err == nil {
		err = work.Err()
	}
	stop()
	if err != nil {
		return err
	}
	mod, err := planEdit(u.mod, plan.Mod)
	if err != nil {
		return err
	}
	before := u.sum
	if before.Generation == 0 {
		before, err = before.File.Snapshot(in.SumText(), 0, 0, s.encoding)
		if err != nil {
			return gocli.ErrUnsafe
		}
	}
	changes := []object{mod}
	if before.Generation != 0 || before.Text() != plan.Sum {
		sum, err := planEdit(before, plan.Sum)
		if err != nil {
			return err
		}
		changes = append(changes, sum)
	}
	if _, err = u.inputs(s.roots); err != nil {
		return err
	}
	req := object{"label": "升级 " + r.Path + " 至 " + r.Candidate, "edit": object{"documentChanges": changes}}
	s.mu.Lock()
	current, valid := s.upgradeSum(d)
	if ctx.Err() != nil {
		s.mu.Unlock()
		return ctx.Err()
	}
	// A refreshed report supersedes the candidate that started this plan.
	if s.docs[u.mod.URI] != d || !valid || current.Generation != u.sum.Generation ||
		d.report.Key != u.key || d.report.CheckedAt != u.checked {
		s.mu.Unlock()
		return gocli.ErrDirty
	}
	u.sum, u.plan, u.sent = before, plan, true
	apply, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	waiter, err := c.DispatchCall(apply, "workspace/applyEdit", req)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	var reply struct {
		Applied      *bool
		FailedChange *int
	}
	if err = waiter.Wait(apply, &reply); err != nil {
		return err
	}
	if reply.Applied != nil && !*reply.Applied && reply.FailedChange == nil {
		return errRejected
	}
	if reply.Applied == nil || reply.FailedChange != nil {
		return errors.New("APPLY_UNCERTAIN")
	}
	select {
	case <-apply.Done():
		return apply.Err()
	case <-u.synced:
		_, err = u.inputs(s.roots)
		return err
	}
}

func (d *openDocument) upgradeCandidate(want target) (update.Result, bool) {
	for i, r := range d.report.Results {
		if !d.parsed.Require[i].Indirect && d.matches(i) && r.Path == want.Path && r.Declared == want.Declared && r.Candidate == want.Candidate {
			return r, true
		}
	}
	return update.Result{}, false
}

func (u *upgrade) confirmed(docs map[string]*openDocument) bool {
	matches := func(before document.Snapshot, want string) bool {
		d := docs[before.URI]
		if before.Generation == 0 && before.Text() == want {
			return d == nil
		}
		return d != nil && d.snapshot.Text() == want && (d.snapshot.Version > before.Version || want == before.Text())
	}
	return matches(u.mod, u.plan.Mod) && matches(u.sum, u.plan.Sum)
}

// Acknowledgement and document sync may arrive in either order. Only the
// expected edits are accepted during this interval. Never undo user input.
func (s *server) observeUpgrade(uri, method string) {
	for _, u := range s.upgrades {
		if uri != u.mod.URI && uri != u.sum.URI {
			continue
		}
		d := s.docs[uri]
		want, expected := u.plan.Mod, "textDocument/didChange"
		if uri == u.sum.URI {
			want = u.plan.Sum
			if u.sum.Generation == 0 {
				expected = "textDocument/didOpen"
			}
		}
		if !u.sent || d == nil || method != expected || d.snapshot.Text() != want {
			u.conflict = true
			u.cancel()
			continue
		}
		if u.confirmed(s.docs) {
			select {
			case u.synced <- struct{}{}:
			default:
			}
		}
	}
}

func (u *upgrade) reply(ctx context.Context, c *jsonrpc2.Conn, err error) {
	if err == nil {
		_ = c.Notify(ctx, "window/showMessage", object{"type": 3, "message": "依赖已在编辑器中升级。" + saveReminder + "。"})
		_ = c.Reply(ctx, u.id, nil)
		return
	}
	code := int64(-32803)
	message := "升级失败，请检查 Go 环境或手动升级。"
	switch {
	case err == errRejected:
		message = "编辑器已拒绝升级，请核对两个文件并重新检查。"
	case u.sent:
		message = "无法确认完整升级，请核对两个缓冲区及 Git 差异。"
	case errors.Is(err, context.Canceled):
		message = "已取消升级。"
	case errors.Is(err, context.DeadlineExceeded):
		message = "升级超时，未提交修改。"
	case errors.Is(err, gocli.ErrDirty):
		message = "模块文件或环境已变化，请保存后重新检查。"
	case errors.Is(err, gocli.ErrUnsafe):
		message = "升级计划包含未确认的变更，请使用 Go 命令行核对。"
	}
	if errors.Is(err, context.Canceled) {
		code = -32800
	}
	_ = c.Notify(ctx, "window/showMessage", object{"type": 2, "message": message})
	_ = c.ReplyWithError(ctx, u.id, &jsonrpc2.Error{Code: code, Message: message})
}
