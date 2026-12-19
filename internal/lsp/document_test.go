package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (p *peer) change(uri string, version int, text string) {
	p.send(object{"method": "textDocument/didChange", "params": object{
		"textDocument":   object{"uri": uri, "version": version},
		"contentChanges": []object{{"text": text}},
	}})
}

func (p *peer) checkHint(uri string, want *edit) {
	p.testing.Helper()
	var hints []struct {
		Position  position
		TextEdits []edit
	}
	q := query(uri)
	q["range"] = span{End: position{Line: 100}}
	p.call("textDocument/inlayHint", q, &hints)
	if want == nil {
		if len(hints) > 0 {
			p.testing.Fatal("unexpected hint", hints)
		}
		return
	}
	if len(hints) != 1 || hints[0].Position != want.Range.End || len(hints[0].TextEdits) != 1 || hints[0].TextEdits[0] != *want {
		p.testing.Fatalf("got %+v, want %+v", hints, want)
	}
}

func (p *peer) actions(uri string, line int) []struct{ Command json.RawMessage } {
	p.testing.Helper()
	q := query(uri)
	at := position{Line: line}
	q["range"] = span{Start: at, End: at}
	var actions []struct{ Command json.RawMessage }
	p.call("textDocument/codeAction", q, &actions)
	return actions
}

func TestFullSyncIsolationAndRepair(t *testing.T) {
	t.Setenv("GOMOD_LSP_P0_DIR", "")
	root := t.TempDir()
	first := testModule(t, root, "one")
	second := testModule(t, root, "two")
	outside := testModule(t, t.TempDir(), "outside")
	p := startWithRoots(t, false, object{"workspaceFolders": []object{{"uri": fileURI(root)}}})
	const line = `require "golang.org/x/mod" "v0.41.0" // 版本 🧪 v0.41.0`
	const text = "module example.com/winc-p0\r\n" + line
	expected := func(row int) *edit {
		return &edit{Range: span{Start: position{Line: row, Character: 27}, End: position{Line: row, Character: 36}}, NewText: `"v0.42.0"`}
	}
	p.open(outside, text)
	p.checkHint(outside, nil)
	p.open(first, text)
	p.open(second, "// 🧪\n"+text)
	p.checkHint(first, expected(1))
	p.checkHint(second, expected(2))
	actions := p.actions(first, 1)
	if len(actions) != 1 {
		t.Fatal(actions)
	}
	p.change(first, 2, "\n\n"+text)
	p.checkHint(first, expected(3))
	p.checkHint(second, expected(2))
	p.request("workspace/executeCommand", actions[0].Command)
	p.response(-32602)
	p.change(first, 3, text+"\nrequire (")
	p.checkHint(first, nil)
	if len(p.actions(first, 3)) != 0 {
		t.Fatal("action after syntax error")
	}
	var hover any
	p.call("textDocument/hover", object{"textDocument": object{"uri": first}, "position": expected(3).Range.Start}, &hover)
	if hover != nil {
		t.Fatal("hover after syntax error")
	}
	p.change(first, 2, text)
	p.checkHint(first, nil)
	p.change(first, 4, text)
	p.checkHint(first, expected(1))
	p.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": first}, "text": "stale"}})
	p.checkHint(first, nil)
	p.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": first}}})
	p.checkHint(first, nil)
	p.change(first, 5, text)
	p.checkHint(first, expected(1))
	p.send(object{"method": "textDocument/didClose", "params": query(second)})
	p.checkHint(second, nil)
	p.checkHint(first, expected(1))
	p.stop()
}

func TestInvalidSyncDisablesEdits(t *testing.T) {
	t.Setenv("GOMOD_LSP_P0_DIR", "")
	uri := testModule(t, t.TempDir(), "module")
	p := start(t, false)
	src := readFile(t, "../../testdata/p0/go.mod")
	for _, change := range []object{
		{"range": span{}, "text": src},
		{"text": 123},
	} {
		p.open(uri, src)
		actions := p.actions(uri, 5)
		if len(actions) != 1 {
			t.Fatal(actions)
		}
		p.send(object{"method": "textDocument/didChange", "params": object{
			"textDocument": object{"uri": uri, "version": 2}, "contentChanges": []object{change},
		}})
		p.checkHint(uri, nil)
		p.request("workspace/executeCommand", actions[0].Command)
		p.response(-32602)
		p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	}
	p.stop()
}

func TestSumSyncOnly(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOMOD_LSP_P0_DIR", root)
	t.Setenv("GOWORK", "off")
	mod := testModule(t, root, ".")
	sum := filepath.Join(root, "go.sum")
	if err := os.WriteFile(sum, []byte(oldSum), 0600); err != nil {
		t.Fatal(err)
	}
	uri := fileURI(sum)
	src := readFile(t, "../../testdata/p0/go.mod")
	p := startWithRoots(t, false, object{"rootUri": fileURI(root)})
	p.open(mod, src)
	// Even valid module text in go.sum must not activate language features.
	p.open(uri, src)
	p.checkHint(uri, nil)
	if actions := p.actions(uri, 5); len(actions) != 0 {
		t.Fatal(actions)
	}
	q := query(uri)
	q["position"] = position{Line: 5, Character: 18}
	p.request("textDocument/hover", q)
	if got := string(p.response(0)); got != "null" {
		t.Fatal(got)
	}
	p.change(uri, 2, oldSum)
	p.send(object{"method": "textDocument/didSave", "params": query(uri)})
	p.pairCommand(mod)
	p.send(object{"method": "textDocument/didSave", "params": object{
		"textDocument": q["textDocument"], "text": "different",
	}})
	if got := p.actions(mod, 5); len(got) != 1 {
		t.Fatal("mismatched save retained go.sum", got)
	}
	p.open(uri, oldSum)
	p.pairCommand(mod)
	p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	if got := p.actions(mod, 5); len(got) != 1 {
		t.Fatal("closed go.sum retained", got)
	}
	p.stop()
}

func TestSaveRefreshesWorkspace(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOMOD_LSP_P0_DIR", root)
	t.Setenv("GOWORK", "auto")
	uri := testModule(t, root, ".")
	sum := filepath.Join(root, "go.sum")
	if err := os.WriteFile(sum, []byte(oldSum), 0600); err != nil {
		t.Fatal(err)
	}
	p := startWithRoots(t, false, object{"rootUri": fileURI(root)})
	p.open(fileURI(sum), oldSum)
	src := readFile(t, "../../testdata/p0/go.mod")
	p.open(uri, src)
	actions := p.actions(uri, 5)
	if len(actions) != 2 {
		t.Fatal(actions)
	}
	if err := os.WriteFile(filepath.Join(root, "go.work"), []byte("go 1.26.0\nuse .\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": uri}}})
	if got := p.actions(uri, 5); len(got) != 1 || !strings.Contains(string(got[0].Command), `"pair":false`) {
		t.Fatal(got)
	}
	p.request("workspace/executeCommand", actions[0].Command)
	p.response(-32602)
	p.stop()
}

func TestPendingRefreshCannotRestoreStaleDocument(t *testing.T) {
	root := t.TempDir()
	a, b := testModule(t, root, "a"), testModule(t, root, "b")
	p := start(t, true)
	src := readFile(t, "../../testdata/p0/go.mod")
	p.open(a, src)
	p.change(a, 2, src+"\ninvalid")
	p.open(b, src)
	m := p.read()
	if m.Method != "workspace/inlayHint/refresh" {
		t.Fatal(m)
	}
	p.send(object{"id": m.ID, "result": nil})
	p.checkHint(a, nil)
	p.checkHint(b, &edit{Range: span{Start: position{Line: 5, Character: 18}, End: position{Line: 5, Character: 25}}, NewText: newVersion})
	p.stop()
}
