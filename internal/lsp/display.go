package lsp

import (
	"context"
	"os"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/sourcegraph/jsonrpc2"
)

type displayMode string

const (
	wave           displayMode = "wave"
	inline         displayMode = "inline"
	both           displayMode = "both"
	displayCommand             = "gomod.setDisplayMode"
)

func configuredMode() displayMode {
	switch mode := displayMode(os.Getenv("GOMOD_LSP_DISPLAY_MODE")); mode {
	case inline, both:
		return mode
	default:
		return wave
	}
}

// Winc caches code actions at the same cursor position, so offer all three
// choices even when one is already active.
func (d *openDocument) displayActions() []object {
	var actions []object
	for _, choice := range []struct {
		mode  displayMode
		title string
	}{{wave, "仅显示波浪线"}, {inline, "仅显示内联提示"}, {both, "波浪线和内联提示"}} {
		arg := target{URI: d.snapshot.URI, Version: d.snapshot.Version, Generation: d.snapshot.Generation, Mode: choice.mode}
		actions = append(actions, object{"title": choice.title, "kind": "quickfix", "command": object{
			"title": choice.title, "command": displayCommand, "arguments": []target{arg},
		}})
	}
	return actions
}

func (s *server) setDisplay(ctx context.Context, c *jsonrpc2.Conn, t target) bool {
	d := s.docs[t.URI]
	if d == nil || d.parsed == nil || d.parsed.Module == sampleModule || d.snapshot.Generation != t.Generation ||
		d.snapshot.Version != t.Version || (t.Mode != wave && t.Mode != inline && t.Mode != both) {
		return false
	}
	if s.mode == t.Mode {
		return true
	}
	s.mode = t.Mode
	for _, doc := range s.docs {
		doc.mode = s.mode
		doc.publish(ctx, c)
	}
	s.queueRefresh(ctx, c)
	return true
}

func (d *openDocument) publish(ctx context.Context, c *jsonrpc2.Conn) {
	// Winc logs window/showMessage. Keep the toolchain warning visible even
	// when dependency updates are configured to use inline hints only.
	if d.parsed != nil && !d.checking && d.report.Err == gocli.ErrNotFound {
		start := d.parsed.ModuleStart
		if r, err := d.snapshot.Range(start, start+len("module")); err == nil {
			d.publishDiagnostics(ctx, c, []object{{"range": r, "severity": 2, "source": "gomod-lsp",
				"code": "GO_NOT_FOUND", "message": missingGoMessage}})
			return
		}
	}
	now := time.Now()
	if d.mode == inline || !d.hasReport() {
		d.clearDiagnostics(ctx, c)
		return
	}
	items := []object{}
	for i, dep := range d.parsed.Require {
		if !d.matches(i) {
			continue
		}
		start, end := dep.VersionStart, dep.VersionEnd
		if d.snapshot.Text()[start] == '"' {
			start++
			end--
		}
		r, err := d.snapshot.Range(start, end)
		if err != nil {
			continue
		}
		version := d.report.Results[i].Candidate
		message := "可更新至 " + version
		if !d.fresh(now) {
			message = "上次候选 " + version + d.staleLabel() + "，检查于 " + d.report.CheckedAt.Local().Format(time.DateTime)
		}
		items = append(items, object{"range": r, "severity": 3, "source": "gomod-lsp", "message": message})
	}
	d.publishDiagnostics(ctx, c, items)
}

func (d *openDocument) publishDiagnostics(ctx context.Context, c *jsonrpc2.Conn, items []object) {
	if len(items) == 0 {
		d.clearDiagnostics(ctx, c)
		return
	}
	d.published = true
	_ = c.Notify(ctx, "textDocument/publishDiagnostics", object{
		"uri": d.snapshot.URI, "version": d.snapshot.Version, "diagnostics": items,
	})
}

func (d *openDocument) clearDiagnostics(ctx context.Context, c *jsonrpc2.Conn) {
	if d.published {
		d.published = false
		// A change may already have advanced the editor's document version.
		_ = c.Notify(ctx, "textDocument/publishDiagnostics", object{"uri": d.snapshot.URI, "diagnostics": []object{}})
	}
}
