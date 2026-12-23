package lsp

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
)

type receivedHint struct {
	Label, Tooltip string
	Position       position
	PaddingLeft    bool
	TextEdits      []edit
}

func (p *peer) hints(uri string, r span) []receivedHint {
	p.testing.Helper()
	var got []receivedHint
	p.call("textDocument/inlayHint", object{"textDocument": object{"uri": uri}, "range": r}, &got)
	return got
}

func (p *peer) refreshed() {
	p.testing.Helper()
	m := p.read()
	if m.Method != "workspace/inlayHint/refresh" {
		p.testing.Fatal(m)
	}
	p.send(object{"id": m.ID, "result": nil})
}

const otherSum = "example.com/other v0.1.0/go.mod h1:/1BhzvtIsY0ng1T3aEDw//TTKQe/yttY8rbkVlfR0xA=\n"

func TestRealHints(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	testproxy.Start(t, nil)
	const text = "module example.com/first\r\n\r\ngo 1.23\r\n// 🧪 v1.0.0\r\nrequire (\r\n\t\"example.com/lib\" \"v1.0.0\" // 保留 v1.0.0\r\n\texample.com/other v0.1.0\r\n)\r\n"
	s := testproxy.Module(t, text, testproxy.Sum+otherSum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := start(t, true)
	p.open(uri, text)
	p.refreshed()
	full := span{End: position{Line: 9}}
	got := p.hints(uri, full)
	if len(got) != 2 {
		t.Fatalf("expected two real candidates, got %+v", got)
	}
	for i, w := range []struct {
		label, newText string
		start, end     int
		note           string
	}{
		{"↑ v1.2.0", `"v1.2.0"`, 19, 27, "已撤回"},
		{"↑ v0.2.0", "v0.2.0", 19, 25, "可更新至 v0.2.0"},
	} {
		h := got[i]
		if strings.Contains(h.Tooltip, "可能不兼容") {
			t.Fatal(h.Tooltip)
		}
		r := span{Start: position{Line: 5 + i, Character: w.start}, End: position{Line: 5 + i, Character: w.end}}
		if h.Label != w.label || !h.PaddingLeft || h.Position != r.End || !slices.Equal(h.TextEdits, []edit{{Range: r, NewText: w.newText}}) {
			t.Fatalf("hint %d: %+v", i, h)
		}
		for _, msg := range []string{w.note, "次版本", "检查时间", "双击", "不更新 go.sum", "go mod tidy"} {
			if !strings.Contains(h.Tooltip, msg) {
				t.Error(msg, h.Tooltip)
			}
		}
		var hover struct {
			Contents struct{ Value string }
			Range    span
		}
		p.call("textDocument/hover", object{"textDocument": object{"uri": uri}, "position": r.Start}, &hover)
		if hover.Range != r || hover.Contents.Value != h.Tooltip {
			t.Fatal(hover, h)
		}
		if hints := p.hints(uri, r); len(hints) != 0 {
			t.Fatal("exclusive end", hints)
		}
		if hints := p.hints(uri, span{Start: r.End, End: position{Line: r.End.Line + 1}}); len(hints) != 1 || hints[0].Label != w.label {
			t.Fatal(hints)
		}
	}
	p.change(uri, 2, text+"require (")
	p.refreshed()
	p.checkHint(uri, nil)
	p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	p.stop()
}

func TestHintIsolationAndUndo(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	testproxy.Start(t, nil)
	alpha := testproxy.Module(t, testproxy.Text+"require example.com/other v0.1.0 // indirect\n", testproxy.Sum+otherSum)
	beta := testproxy.Module(t, "module example.com/beta\n\ngo 1.23\n\nrequire example.com/other v0.1.0\n", otherSum)
	a, b := fileURI(filepath.Join(alpha.ModuleRoot, "go.mod")), fileURI(filepath.Join(beta.ModuleRoot, "go.mod"))
	p := start(t, false)
	p.open(a, alpha.Text())
	p.open(b, beta.Text())
	p.expectStatus(a, "v1.2.0")
	p.expectStatus(b, "v0.2.0")
	want := func(start int, next string) *edit {
		return &edit{Range: span{Start: position{Line: 4, Character: start}, End: position{Line: 4, Character: start + 6}}, NewText: next}
	}
	p.checkHint(a, want(24, "v1.2.0"))
	p.checkHint(b, want(26, "v0.2.0"))
	p.change(a, 2, strings.Replace(alpha.Text(), "v1.0.0", "v1.2.0", 1))
	p.checkHint(a, nil)
	p.checkHint(b, want(26, "v0.2.0"))
	p.change(a, 3, alpha.Text())
	p.expectStatus(a, "v1.2.0")
	p.checkHint(a, want(24, "v1.2.0"))
	p.send(object{"method": "textDocument/didClose", "params": query(a)})
	p.checkHint(a, nil)
	p.checkHint(b, want(26, "v0.2.0"))
	p.stop()
}

func TestHintGuards(t *testing.T) {
	snap, err := (document.File{}).Snapshot(testproxy.Text, 1, 1, document.UTF16)
	if err != nil {
		t.Fatal(err)
	}
	f, err := modfile.Parse(snap.Text())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	dep := f.Require[0]
	valid := update.Result{Path: dep.Path, Declared: dep.Declared, Selected: "v1.0.1", State: update.Available, Candidate: "v1.0.2", Kind: "patch", Deprecated: "moved"}
	d := openDocument{snapshot: snap, parsed: f, report: update.Report{Results: []update.Result{valid}, CheckedAt: now, ExpiresAt: now.Add(time.Minute)}}
	all := span{End: position{Line: 100}}
	if got := d.hints(all, now); len(got) != 1 {
		t.Fatal(got)
	}
	for _, msg := range []string{"补丁版本", "Go 选中 v1.0.1", "已废弃"} {
		if !strings.Contains(d.description(0, now), msg) {
			t.Fatal(msg)
		}
	}
	none := func(at time.Time) {
		t.Helper()
		if got := d.hints(all, at); len(got) != 0 {
			t.Fatalf("unsafe edit %+v", got)
		}
	}
	readOnly := func(at time.Time, label string) {
		t.Helper()
		got := d.hints(all, at)
		if len(got) != 1 || got[0]["textEdits"] != nil || got[0]["label"] != "↑ v1.0.2（"+label+"）" ||
			!strings.Contains(got[0]["tooltip"].(string), "上次检查") || strings.Contains(got[0]["tooltip"].(string), "双击") {
			t.Fatalf("expected read-only candidate, got %+v", got)
		}
	}
	readOnly(d.report.ExpiresAt, "已过期")
	d.checking = true
	readOnly(now, "刷新中")
	d.checking = false
	d.report.Err = gocli.ErrProxy
	readOnly(now, "已过期")
	d.report.Err = nil
	for _, state := range []update.State{update.Unknown, update.Current, update.Replaced, update.Excluded, update.Filtered} {
		d.report.Results[0].State = state
		none(now)
	}
	d.report.Results[0] = valid
	d.report.Results[0].Declared = "v0.0.1"
	none(now)
	d.report.Results[0] = valid
	d.report.Results[0].Path = "example.com/different"
	none(now)
	d.report.Results = nil
	none(now)
}
