package lsp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/sourcegraph/jsonrpc2"
)

const probeCommand = "gomod.p0.apply"

type target struct {
	Mode          displayMode `json:"mode,omitempty"`
	URI           string      `json:"uri"`
	Version       int32       `json:"version"`
	Generation    uint64      `json:"generation"`
	SumGeneration uint64      `json:"sumGeneration,omitempty"`
	Path          string      `json:"path,omitempty"`
	Declared      string      `json:"declared,omitempty"`
	Candidate     string      `json:"candidate,omitempty"`
	Pair          bool        `json:"pair"`
}

type pendingEdit struct {
	id             jsonrpc2.ID
	cancel         context.CancelFunc
	modURI, sumURI string
	closed         bool
}

func (s *server) actions(uri string, d *openDocument) []object {
	action := func(title string, sum *openDocument) object {
		arg := target{URI: uri, Version: d.snapshot.Version, Generation: d.snapshot.Generation}
		if sum != nil {
			arg.Pair = true
			arg.SumGeneration = sum.snapshot.Generation
		}
		return object{"title": title, "kind": "quickfix", "command": object{"title": title, "command": probeCommand, "arguments": []target{arg}}}
	}
	list := []object{action("P0 测试：仅修改样例版本", nil)}
	if !s.pairSent && s.fixture(d.snapshot.File) {
		if sum := s.sumFor(d.snapshot.ModuleRoot); sum != nil {
			list = append(list, action("P0 测试：修改样例 go.mod 和 go.sum", sum))
		}
	}
	return list
}

func (s *server) fixture(file document.File) bool {
	if !filepath.IsAbs(s.dir) || file.WorkFile != "" || file.WorkErr != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(file.ModuleRoot, filepath.Clean(s.dir))
	}
	return file.ModuleRoot == filepath.Clean(s.dir)
}

const oldSum = `golang.org/x/mod v0.41.0 h1:qJmnOUb4YB+FsEuM3HcWucdZASCPGhsX6uljO6pog0c=
golang.org/x/mod v0.41.0/go.mod h1:Ek9pY8RKWXwsWvd3rQiHYtMqkjSUV+s1Rj7j4H5Ur6o=
`
const newSum = `golang.org/x/mod v0.42.0 h1:ICeL3t2L30ljSPHHxDnR4fqVcBt/zR2zJAb9juavmQg=
golang.org/x/mod v0.42.0/go.mod h1:u5fzIrRInkL8MaO1cbRkUHT64v303YIT5KEqpNr7jRs=
`

func documentEdit(doc document.Snapshot, e edit) object {
	return object{"textDocument": object{"uri": doc.URI, "version": doc.Version}, "edits": []edit{e}}
}

func (s *server) sumFor(root string) *openDocument {
	var sum *openDocument
	for _, d := range s.docs {
		if d.snapshot.IsSum && d.snapshot.ModuleRoot == root {
			if sum != nil || d.snapshot.Version <= 0 {
				return nil // Ambiguous or unsynchronized go.sum.
			}
			sum = d
		}
	}
	return sum
}

func (s *server) sumEdit(mod, sum document.Snapshot) (object, error) {
	file, err := document.Resolve(mod.URI, s.roots)
	if err != nil || !s.fixture(file) {
		return nil, errors.New("not the P0 fixture directory")
	}
	if strings.ReplaceAll(sum.Text(), "\r\n", "\n") != oldSum {
		return nil, errors.New("open the saved P0 go.sum in this session")
	}
	for name, want := range map[string]string{"go.mod": mod.Text(), "go.sum": sum.Text()} {
		path := filepath.Join(file.ModuleRoot, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
			return nil, errors.New("missing or invalid P0 fixture file")
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			return nil, errors.New("P0 fixture changed")
		}
	}
	at := position{Line: 2}
	insert := newSum
	if strings.Contains(sum.Text(), "\r\n") {
		insert = strings.ReplaceAll(insert, "\n", "\r\n")
	}
	return documentEdit(sum, edit{span{Start: at, End: at}, insert}), nil
}

func (s *server) execute(ctx context.Context, c *jsonrpc2.Conn, id jsonrpc2.ID, p params) error {
	if !s.apply || p.Command != probeCommand || len(p.Arguments) != 1 {
		return errors.New("unsupported command or arguments")
	}
	if s.pending != nil {
		return errors.New("edit already pending")
	}
	t := p.Arguments[0]
	d := s.docs[t.URI]
	if d == nil || !d.ready || d.snapshot.Version != t.Version || d.snapshot.Generation != t.Generation {
		return errors.New("stale P0 action")
	}
	changes := []object{documentEdit(d.snapshot, *d.change)}
	var sumURI string
	if t.Pair {
		if !s.fixture(d.snapshot.File) {
			return errors.New("P0 pair unavailable for this snapshot")
		}
		if s.pairSent {
			return errors.New("P0 pair already dispatched; check both buffers")
		}
		sum := s.sumFor(d.snapshot.ModuleRoot)
		if sum == nil || sum.snapshot.Generation != t.SumGeneration {
			return errors.New("missing or stale P0 go.sum")
		}
		sumURI = sum.snapshot.URI
		change, err := s.sumEdit(d.snapshot, sum.snapshot)
		if err != nil {
			return err
		}
		changes = append(changes, change)
		// Never repeat this experiment in the same session, even after timeout.
		s.pairSent = true
	}
	call, cancel := context.WithTimeout(ctx, 10*time.Second)
	pending := &pendingEdit{id: id, cancel: cancel, modURI: t.URI, sumURI: sumURI}
	s.pending = pending
	s.debug("workspace/executeCommand files=%d", len(changes))
	req := object{"label": "P0 样例编辑", "edit": object{"documentChanges": changes}}
	waiter, err := c.DispatchCall(call, "workspace/applyEdit", req)
	if err != nil {
		cancel()
		s.pending = nil
		return errors.New("cannot send workspace edit")
	}
	go func() {
		defer cancel()
		var reply struct {
			Applied      *bool
			FailedChange *int
		}
		err := waiter.Wait(call, &reply)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.pending = nil
		var failure *jsonrpc2.Error
		switch {
		case errors.Is(err, context.Canceled):
			failure = &jsonrpc2.Error{Code: -32800, Message: "cancelled after dispatch; check both buffers"}
		case err != nil || reply.Applied == nil:
			failure = &jsonrpc2.Error{Code: -32603, Message: "edit result unknown; check buffers"}
		case !*reply.Applied || reply.FailedChange != nil:
			failure = &jsonrpc2.Error{Code: -32803, Message: "edit refused or incomplete; check buffers"}
		case pending.closed:
			failure = &jsonrpc2.Error{Code: -32803, Message: "document closed during edit; check both buffers"}
		}
		s.debug("workspace/applyEdit acknowledged=%t", failure == nil)
		if failure != nil {
			_ = c.ReplyWithError(ctx, id, failure)
			return
		}
		_ = c.Reply(ctx, id, nil)
	}()
	return nil
}
