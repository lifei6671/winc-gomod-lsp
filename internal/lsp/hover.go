package lsp

import (
	"context"
	"strings"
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
	i, _, _ := d.dependencyAt(p)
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
			finish := s.progress(ctx, c, "正在获取更新日志")
			text, e := s.checker.Notes(ctx, d.snapshot, key, result)
			finish()
			if e == nil {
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

// Winc renders fenced code and horizontal rules distinctly, but flattens
// headings and emphasis. Never treat a module's release notes as markup.
func (d *openDocument) updateCard(i int) string {
	dep, r := d.parsed.Require[i], d.report.Results[i]
	title := dep.Path
	if dep.Indirect {
		title += "（间接依赖）"
	}
	var b strings.Builder
	b.WriteString("```text\n" + dep.Declared + "  →  " + r.Candidate + "    " + updateKind(r) + "更新\n```\n\n")
	paragraph := func(text string) {
		for line := range strings.SplitSeq(text, "\n") {
			if line = strings.TrimSpace(line); line == "" {
				continue
			}
			for _, ch := range line {
				if strings.ContainsRune("\\`*_{}[]<>()#+-!|~$&", ch) {
					b.WriteByte('\\')
				}
				b.WriteRune(ch)
			}
			b.WriteString("\n\n")
		}
	}
	paragraph(title)
	paragraph(d.warnings(i))
	if d.standalone {
		paragraph("独立模块检查，未应用 go.work")
	}
	if d.mode != wave {
		paragraph(editReminder)
	}
	if note := d.releaseNote(i); note != "" {
		b.WriteString("---\n\n")
		switch {
		case d.hover != nil && d.hover.index == i:
			paragraph("更新日志" + note)
		case note == "未找到该版本的日志":
			paragraph("此版本暂无更新日志")
		case note == "暂时无法获取":
			paragraph("更新日志暂时无法获取")
		default:
			paragraph("更新日志")
			for line := range strings.SplitSeq(note, "\n") {
				b.WriteString("- ")
				if len(line) > 2 && strings.ContainsRune("-*+", rune(line[0])) && line[1] == ' ' {
					line = line[2:]
				}
				paragraph(line)
			}
		}
	}
	b.WriteString("---\n\n")
	if !r.Published.IsZero() {
		b.WriteString("发布于 " + r.Published.Local().Format("2006-01-02 15:04 -07:00") + "\n\n")
	}
	b.WriteString("检查于 " + d.report.CheckedAt.Local().Format("2006-01-02 15:04"))
	return strings.TrimSpace(b.String())
}
