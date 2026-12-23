package lsp

import (
	"context"
	"fmt"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
	"github.com/sourcegraph/jsonrpc2"
)

const refreshCommand = "gomod.refresh"
const missingGoMessage = "找不到 Go，无法检查依赖更新。请安装 Go 或将 go 加入 PATH，然后完全退出并重开 Winc。"

func (d *openDocument) queryable() bool {
	if d == nil || d.parsed == nil || d.parsed.Module == sampleModule {
		return false
	}
	for _, r := range d.parsed.Require {
		if (!r.Indirect || d.indirect) && r.Path != "go" && r.Path != "toolchain" && r.Path != d.parsed.Module {
			return true
		}
	}
	return false
}

func (d *openDocument) refreshAction() object {
	const title = "重新检查依赖版本"
	arg := target{URI: d.snapshot.URI, Version: d.snapshot.Version, Generation: d.snapshot.Generation}
	return object{"title": title, "kind": "quickfix", "command": object{"title": title, "command": refreshCommand, "arguments": []target{arg}}}
}

func (s *server) refreshDocument(ctx context.Context, c *jsonrpc2.Conn, t target) bool {
	d := s.docs[t.URI]
	if !d.queryable() || t.Pair || t.Version != d.snapshot.Version || t.Generation != d.snapshot.Generation {
		return false
	}
	if !d.checking {
		s.schedule(ctx, c, d, false, true)
	}
	return true
}

// schedule is called with the session lock held. Only publish a result to the
// exact open document that requested it, including after a retry.
func (s *server) schedule(session context.Context, c *jsonrpc2.Conn, d *openDocument, debounce, force bool) {
	d.cancelHover()
	d.notes = nil
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	if d.cancel != nil {
		d.cancel()
	}
	ctx, cancel := context.WithCancel(session)
	d.cancel = cancel
	d.checking = true
	if len(d.report.Results) != 0 {
		d.publish(session, c)
		s.queueRefresh(session, c)
	}
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		defer cancel()
		if debounce && !waitFor(ctx, 350*time.Millisecond) {
			return
		}
		title := "正在检查依赖版本"
		if force {
			title = "正在重新检查依赖版本"
		}
		for attempt := 0; ; attempt++ {
			started := time.Now()
			// A module directory may have become a junction during backoff.
			file, err := document.Resolve(d.snapshot.URI, s.roots)
			r := update.Report{Err: gocli.ErrFiles}
			if err == nil && file.ModuleRoot == d.snapshot.ModuleRoot {
				finish := s.progress(ctx, c, title)
				r = s.checker.Check(ctx, d.snapshot, d.parsed, force && attempt == 0)
				finish()
			}
			s.mu.Lock()
			if ctx.Err() != nil || s.docs[d.snapshot.URI] != d || s.shutdown {
				s.mu.Unlock()
				s.debug("check cancelled generation=%d", d.snapshot.Generation)
				return
			}
			// The document can outlive its cache entry. Retain its last successful
			// result only for the same verified files, toolchain and environment.
			if r.Err != nil && r.Err != gocli.ErrDirty && r.Key.Root != "" && r.Key == d.report.Key && len(r.Results) == 0 {
				r.Results, r.CheckedAt, r.ExpiresAt = d.report.Results, d.report.CheckedAt, d.report.ExpiresAt
			}
			d.report = r
			d.standalone = file.WorkFile != "" || file.WorkErr != nil
			d.checking = false
			if r.Err == gocli.ErrNotFound && !s.goMissingNotified {
				s.goMissingNotified = true
				_ = c.Notify(session, "window/showMessage", object{"type": 2, "message": missingGoMessage})
			}
			d.publish(session, c)
			retry := s.auto && attempt < 5 && !r.RetryAt.IsZero()
			if !retry && len(r.Results) != 0 {
				s.scheduleExpiry(session, c, d)
			}
			s.debug("check generation=%d hit=%t count=%d error=%v elapsed=%s", d.snapshot.Generation, r.Hit, len(r.Results), r.Err, time.Since(started))
			s.queueRefresh(session, c)
			s.mu.Unlock()
			if !retry || !waitFor(ctx, time.Until(r.RetryAt)) {
				return
			}
			s.mu.Lock()
			if ctx.Err() != nil {
				s.mu.Unlock()
				return
			}
			d.checking = true
			if len(d.report.Results) != 0 {
				d.publish(session, c)
				s.queueRefresh(session, c)
			}
			s.mu.Unlock()
		}
	}()
}

// Called with s.mu held. An already-fired timer can still be waiting for
// the lock when a manual refresh, document replacement or shutdown wins.
func (s *server) scheduleExpiry(session context.Context, c *jsonrpc2.Conn, d *openDocument) {
	delay := time.Until(d.report.ExpiresAt)
	if d.report.Err != nil {
		if !s.auto {
			return
		}
		// Resume the regular cadence after a failed cycle, never immediately
		// re-arm an already expired result or bypass the proxy backoff.
		delay = max(d.report.ExpiresAt.Sub(d.report.CheckedAt), time.Until(d.report.RetryAt))
	}
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.shutdown || s.docs[d.snapshot.URI] != d || d.timer != timer {
			return
		}
		d.timer = nil
		if s.auto {
			s.schedule(session, c, d, false, false)
			return
		}
		d.cancelHover()
		d.publish(session, c)
		s.queueRefresh(session, c)
	})
	d.timer = timer
}

func (d *openDocument) staleLabel() string {
	if d.checking {
		return "（刷新中）"
	}
	return "（已过期）"
}

func waitFor(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (s *server) queueRefresh(session context.Context, c *jsonrpc2.Conn) {
	if !s.refresh || s.refreshTimer != nil {
		return
	}
	s.refreshTimer = time.AfterFunc(100*time.Millisecond, func() {
		s.mu.Lock()
		s.refreshTimer = nil
		stop := s.shutdown
		s.mu.Unlock()
		if stop {
			return
		}
		ctx, cancel := context.WithTimeout(session, 5*time.Second)
		defer cancel()
		err := c.Call(ctx, "workspace/inlayHint/refresh", nil, nil)
		s.debug("workspace/inlayHint/refresh acknowledged=%t", err == nil)
	})
}

func (d *openDocument) dependencyAt(p position) (index, start, end int) {
	off, err := d.snapshot.Offset(p)
	if err != nil {
		return -1, 0, 0
	}
	for i, dep := range d.parsed.Require {
		if dep.Indirect && !d.indirect {
			continue
		}
		if off >= dep.VersionStart && off < dep.VersionEnd {
			return i, dep.VersionStart, dep.VersionEnd
		}
		if off >= dep.PathStart && off < dep.PathEnd {
			return i, dep.PathStart, dep.PathEnd
		}
	}
	return -1, 0, 0
}

func (d *openDocument) status(p position) object {
	i, start, end := d.dependencyAt(p)
	if i < 0 {
		return nil
	}
	r, err := d.snapshot.Range(start, end)
	if err != nil {
		return nil
	}
	now := time.Now()
	if d.markdown && d.fresh(now) && d.matches(i) {
		return object{"contents": object{"kind": "markdown", "value": d.updateCard(i)}, "range": r}
	}
	return object{"contents": object{"kind": "plaintext", "value": d.description(i, now)}, "range": r}
}

func (d *openDocument) description(i int, now time.Time) string {
	dep := d.parsed.Require[i]
	if d.upgraded == dep.Path {
		return dep.Path + " " + dep.Declared + "\n" + saveReminder
	}
	value := dep.Path
	if dep.Indirect {
		value += "（间接依赖）"
	}
	value += "\n当前版本 " + dep.Declared + "\n" + d.summary(i, now)
	if d.standalone {
		value += "\n独立模块检查，未应用 go.work"
	}
	return value
}

func (d *openDocument) summary(i int, now time.Time) string {
	report := d.report
	var text string
	switch {
	case d.checking:
		text = "正在检查依赖版本"
	case report.Err == gocli.ErrDirty:
		text = "请保存 go.mod 后重新检查"
	case report.Err == context.DeadlineExceeded:
		text = "检查超时（QUERY_TIMEOUT）"
	case report.Err == gocli.ErrSum:
		text = "缺少依赖校验和，请检查 go.sum（SUM_REQUIRED）"
	case report.Err == gocli.ErrNotFound:
		text = missingGoMessage + "（GO_NOT_FOUND）"
	case report.Err == gocli.ErrTooOld:
		text = "请安装或选择合适的 Go 工具链（" + report.Err.Error() + "）"
	case report.Err != nil:
		text = "检查失败（" + report.Err.Error() + "）"
	case len(report.Results) == 0:
		return "尚未检查"
	case !now.Before(report.ExpiresAt):
		text = "请重新检查依赖版本"
	}
	if i >= len(report.Results) {
		return text
	}
	r := report.Results[i]
	if text != "" {
		if r.Candidate != "" {
			text += "\n上次候选 " + r.Candidate + "（已过期）"
		}
		return text + "\n上次检查 " + report.CheckedAt.Local().Format(time.DateTime)
	}
	switch r.State {
	case update.Available:
		if !d.matches(i) {
			return "请重新检查依赖版本"
		}
		text = "可更新至 " + r.Candidate + "\n升级类型 " + updateKind(r)
		if r.Published.IsZero() {
			text += "\n发布时间 未提供"
		} else {
			text += "\n发布时间 " + r.Published.Local().Format("2006-01-02 15:04 -07:00")
		}
		if note := d.releaseNote(i); note != "" {
			text += "\n更新日志 " + note
		}
	case update.Current:
		text += "未发现可用更新"
	case update.Replaced:
		text += "模块已替换"
	case update.Excluded:
		text += "版本已排除"
	case update.Filtered:
		text += "候选不符合更新策略"
	default:
		text += "无法确认更新"
	}
	text += d.warnings(i)
	text = fmt.Sprintf("%s\n检查时间 %s", text, report.CheckedAt.Local().Format(time.DateTime))
	if r.State == update.Available && d.mode != wave {
		text += "\n" + editReminder
	}
	return text
}

const editReminder = "双击提示只改版本声明，不更新 go.sum。\n保存后可运行 go mod tidy 并测试项目。"

func updateKind(r update.Result) string {
	switch r.Kind {
	case "prerelease":
		return "预发布版"
	case "release":
		return "正式版"
	case "minor":
		return "次版本"
	}
	return "补丁版本"
}

func (d *openDocument) releaseNote(i int) string {
	if d.hover != nil && d.hover.index == i {
		return "加载中，完成后请在依赖名和版本号之间切换悬停"
	}
	return d.notes[i]
}

func (d *openDocument) warnings(i int) string {
	r := d.report.Results[i]
	var text string
	if r.Selected != "" && r.Selected != d.parsed.Require[i].Canonical {
		text += "\nGo 选中 " + r.Selected
	}
	if len(r.Retracted) > 0 {
		text += "\nGo 报告选中版本已撤回"
	}
	if r.Deprecated != "" {
		text += "\nGo 报告模块已废弃"
	}
	return text
}
