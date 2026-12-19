package lsp

import (
	"context"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/sourcegraph/jsonrpc2"
)

type hoverRequest struct {
	id      jsonrpc2.ID
	cancel  context.CancelFunc
	index   int
	replied bool
}

func (d *openDocument) cancelHover() {
	if d.hover != nil {
		d.hover.cancel()
		d.hover = nil
	}
}

// The first hover can populate the Go cache. Send the version details promptly
// on slow proxies and retain the finished excerpt for the next hover.
func (s *server) requestNotes(session context.Context, c *jsonrpc2.Conn, id jsonrpc2.ID, d *openDocument, p position) bool {
	if !s.changelog || !d.fresh(time.Now()) {
		return false
	}
	i := d.dependencyAt(p)
	if i < 0 || !d.matches(i) {
		return false
	}
	if d.notes[i] != "" {
		return false
	}
	if d.hover != nil {
		if d.hover.index == i {
			return false
		}
		d.cancelHover()
	}
	ctx, cancel := context.WithTimeout(session, 8*time.Second)
	req := &hoverRequest{id: id, index: i, cancel: cancel}
	d.hover = req
	key, result := d.report.Key, d.report.Results[i]
	timer := time.AfterFunc(600*time.Millisecond, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if d.hover == req && !s.shutdown {
			req.replied = true
			_ = c.Reply(session, id, d.status(p))
		}
	})
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		defer cancel()
		defer timer.Stop()
		note := "暂时无法获取"
		file, err := document.Resolve(d.snapshot.URI, s.roots)
		if err == nil && file.ModuleRoot == d.snapshot.ModuleRoot {
			if text, e := s.checker.Notes(ctx, d.snapshot, key, result); e == nil {
				note = text
				if note == "" {
					note = "未找到该版本的日志"
				}
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.shutdown {
			return
		}
		if d.hover != req {
			if !req.replied {
				_ = c.ReplyWithError(session, id, &jsonrpc2.Error{Code: -32800, Message: "hover cancelled"})
			}
			return
		}
		d.hover = nil
		if d.fresh(time.Now()) {
			if d.notes == nil {
				d.notes = make(map[int]string)
			}
			d.notes[i] = note
		}
		if !req.replied {
			_ = c.Reply(session, id, d.status(p))
		}
	}()
	return true
}
