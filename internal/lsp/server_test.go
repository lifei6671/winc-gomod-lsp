package lsp

import (
	"bufio"
	"encoding/json"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"
)

type message struct {
	ID     int
	Method string
	Result json.RawMessage
	Error  *jsonrpc2.Error
	Params struct {
		Token string
		Value struct {
			Kind, Title string
			Percentage  *int
		}
		URI         string
		Version     int32
		Diagnostics []struct {
			Range           span
			Severity        int
			Message, Source string
		}
		Message string
		Edit    struct {
			DocumentChanges []struct {
				TextDocument struct {
					URI     string
					Version json.RawMessage
				}
				Edits []edit
			}
		}
	}
}

type peer struct {
	testing *testing.T
	net.Conn
	reader *bufio.Reader
	exit   chan int
}

func (p *peer) send(v object) {
	p.testing.Helper()
	v["jsonrpc"] = "2.0"
	if err := (jsonrpc2.VSCodeObjectCodec{}).WriteObject(p.Conn, v); err != nil {
		p.testing.Fatal(err)
	}
}

func (p *peer) read() message {
	p.testing.Helper()
	var m message
	if err := (jsonrpc2.VSCodeObjectCodec{}).ReadObject(p.reader, &m); err != nil {
		p.testing.Fatal(err)
	}
	return m
}

func (p *peer) request(method string, params any) {
	p.send(object{"id": 42, "method": method, "params": params})
}

func (p *peer) response(code int) json.RawMessage {
	p.testing.Helper()
	m := p.read()
	if m.ID != 42 || m.Method != "" || (code == 0 && (m.Error != nil || m.Result == nil)) || (code != 0 && (m.Error == nil || m.Error.Code != int64(code))) {
		p.testing.Fatalf("expected response code %d, got %+v", code, m)
	}
	return m.Result
}

func (p *peer) call(method string, params, out any) {
	p.testing.Helper()
	p.request(method, params)
	b := p.response(0)
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			p.testing.Fatal(err)
		}
	}
}

func start(t *testing.T, refresh bool) *peer {
	t.Helper()
	return startWithRoots(t, refresh, object{})
}

func startWithRoots(t *testing.T, refresh bool, init object) *peer {
	// Keep the original inlay and solver tests isolated from hover downloads.
	t.Helper()
	t.Setenv("GOMOD_LSP_DISPLAY_MODE", "inline")
	t.Setenv("GOMOD_LSP_CHANGELOG", "false")
	t.Setenv("GOMOD_LSP_CHECK_INDIRECT", "false")
	return startConfigured(t, refresh, init)
}

func startConfigured(t *testing.T, refresh bool, init object) *peer {
	t.Helper()
	return startClient(t, refresh, init, nil)
}

func startClient(t *testing.T, refresh bool, init, window object) *peer {
	t.Helper()
	return startClientInterval(t, refresh, init, window, configuredInterval())
}

func startClientInterval(t *testing.T, refresh bool, init, window object, interval time.Duration) *peer {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	if err := a.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	p := &peer{t, a, bufio.NewReader(a), make(chan int, 1)}
	go func() { p.exit <- serve(b, b, os.Getenv("GOMOD_LSP_CHECK_INDIRECT") == "true", interval) }()
	caps := object{"workspace": object{"applyEdit": true, "workspaceEdit": object{"documentChanges": true}, "inlayHint": object{"refreshSupport": refresh}}}
	if text, ok := init["textDocument"]; ok {
		caps["textDocument"] = text
		delete(init, "textDocument")
	}
	if window != nil {
		caps["window"] = window
	}
	want := "utf-16"
	if refresh {
		caps["general"] = object{"positionEncodings": []string{"utf-32", "utf-16"}}
		want = "utf-32"
	}
	var result struct {
		Capabilities struct {
			PositionEncoding                 string
			InlayHintProvider, HoverProvider bool
			SemanticTokensProvider           struct {
				Full   bool
				Legend struct{ TokenTypes, TokenModifiers []string }
			}
		}
	}
	init["capabilities"] = caps
	p.call("initialize", init, &result)
	if c := result.Capabilities; c.PositionEncoding != want || !c.InlayHintProvider || !c.HoverProvider {
		t.Fatal(c)
	}
	if c := result.Capabilities.SemanticTokensProvider; !c.Full || !slices.Equal(c.Legend.TokenTypes, []string{"keyword", "string", "number", "comment"}) || c.Legend.TokenModifiers == nil || len(c.Legend.TokenModifiers) != 0 {
		t.Fatal(c)
	}
	p.send(object{"method": "initialized", "params": object{}})
	return p
}

func (p *peer) stop() {
	p.call("shutdown", nil, nil)
	p.sendExit()
}

func (p *peer) sendExit() {
	p.testing.Helper()
	p.send(object{"method": "exit"})
	select {
	case code := <-p.exit:
		if code != 0 {
			p.testing.Fatalf("exit=%d", code)
		}
	case <-time.After(2 * time.Second):
		p.testing.Fatal("did not exit")
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (p *peer) open(uri, text string) {
	p.send(object{"method": "textDocument/didOpen", "params": object{"textDocument": object{"uri": uri, "version": 1, "text": text, "languageId": "go-mod-deps"}}})
}

func query(uri string) object {
	return object{"textDocument": object{"uri": uri}, "range": span{Start: position{Line: 5}, End: position{Line: 6}}, "context": object{"diagnostics": []any{}}}
}

func fileURI(name string) string {
	name = filepath.ToSlash(name)
	if runtime.GOOS == "windows" {
		name = "/" + name
	}
	return (&url.URL{Scheme: "file", Path: name}).String()
}

func testModule(t *testing.T, root, name string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(path, []byte("module example.com/on-disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return fileURI(path)
}

func TestRefreshEditAndReopen(t *testing.T) {
	t.Setenv("GOMOD_LSP_P0_DIR", "")
	p := start(t, true)
	uri := testModule(t, t.TempDir(), "demo 中")
	src := strings.ReplaceAll(readFile(t, "../../testdata/p0/go.mod"), "\r\n", "\n")
	src = strings.ReplaceAll(src, "\n", "\r\n")
	p.open(uri, src)
	q := query(uri)
	var hints []struct {
		Position       position
		Label, Tooltip string
		TextEdits      []edit
	}
	p.call("textDocument/inlayHint", q, &hints)
	if len(hints) != 0 {
		t.Fatal(hints)
	}
	m := p.read()
	if m.Method != "workspace/inlayHint/refresh" {
		t.Fatal(m)
	}
	p.send(object{"id": m.ID, "result": nil})
	p.call("textDocument/inlayHint", q, &hints)
	if len(hints) != 1 {
		t.Fatal(hints)
	}
	h := hints[0]
	want := edit{span{Start: position{Line: 5, Character: 18}, End: position{Line: 5, Character: 25}}, "v0.42.0"}
	if h.Label != "↑ v0.42.0" || h.Position != want.Range.End || len(h.TextEdits) != 1 || h.TextEdits[0] != want || !strings.Contains(h.Tooltip, "go.sum") {
		t.Fatal(h)
	}
	var hover struct{ Contents struct{ Value string } }
	p.call("textDocument/hover", object{"textDocument": q["textDocument"], "position": want.Range.Start}, &hover)
	if hover.Contents.Value != h.Tooltip {
		t.Fatal(hover)
	}
	var actions []struct{ Command json.RawMessage }
	p.call("textDocument/codeAction", q, &actions)
	if len(actions) != 1 {
		t.Fatal(actions)
	}
	q["range"] = span{End: want.Range.End}
	p.call("textDocument/inlayHint", q, &hints)
	if len(hints) != 0 {
		t.Fatal("exclusive range end")
	}
	q = query(uri)
	for _, version := range []int{2, 1} {
		text := src
		if version == 2 {
			text = strings.Replace(src, oldVersion, newVersion, 1)
		}
		p.send(object{"method": "textDocument/didChange", "params": object{"textDocument": object{"uri": uri, "version": version}, "contentChanges": []object{{"text": text}}}})
	}
	p.call("textDocument/inlayHint", q, &hints)
	if len(hints) != 0 {
		t.Fatal("stale hint")
	}
	p.request("workspace/executeCommand", actions[0].Command)
	p.response(-32602)
	p.send(object{"method": "textDocument/didClose", "params": q})
	p.open(uri, src)
	m = p.read()
	if m.Method != "workspace/inlayHint/refresh" {
		t.Fatal(m)
	}
	p.send(object{"id": m.ID, "result": nil})
	p.request("workspace/executeCommand", actions[0].Command)
	p.response(-32602)
	p.send(object{"method": "textDocument/didClose", "params": q})
	p.call("textDocument/inlayHint", q, &hints)
	if len(hints) != 0 {
		t.Fatal("closed document")
	}
	p.stop()
}

func (p *peer) pairCommand(uri string) json.RawMessage {
	p.testing.Helper()
	actions := p.actions(uri, 5)
	if len(actions) != 2 {
		p.testing.Fatal(actions)
	}
	return actions[1].Command
}

func TestApplyEdit(t *testing.T) {
	t.Setenv("GOWORK", "off")
	dir := filepath.Join(t.TempDir(), "模块 1")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOMOD_LSP_P0_DIR", dir)
	mod := filepath.Join(dir, "go.mod")
	sum := filepath.Join(dir, "go.sum")
	src := readFile(t, "../../testdata/p0/go.mod")
	uri := fileURI(mod)
	if err := os.WriteFile(mod, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	p := start(t, false)
	p.open(uri, src)
	actions := p.actions(uri, 5)
	if len(actions) != 1 {
		t.Fatal(actions)
	}
	one := actions[0].Command
	p.request("workspace/executeCommand", object{"command": "arbitrary"})
	p.response(-32602)
	if err := os.WriteFile(sum, []byte(oldSum), 0600); err != nil {
		t.Fatal(err)
	}
	p.open(fileURI(sum), oldSum)
	pair := p.pairCommand(uri)
	if err := os.Remove(sum); err != nil {
		t.Fatal(err)
	}
	p.request("workspace/executeCommand", pair)
	p.response(-32602)
	if _, err := os.Stat(sum); !os.IsNotExist(err) {
		t.Fatal("created go.sum")
	}
	for _, content := range []string{"changed", oldSum} {
		if err := os.WriteFile(sum, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if content != oldSum {
			p.request("workspace/executeCommand", pair)
			p.response(-32602)
		}
	}
	p.change(fileURI(sum), 2, "\n"+oldSum)
	p.request("workspace/executeCommand", p.pairCommand(uri))
	p.response(-32602)
	p.change(fileURI(sum), 3, oldSum)
	// Even identical text cannot revive an action from an older generation.
	p.request("workspace/executeCommand", pair)
	p.response(-32602)
	pair = p.pairCommand(uri)
	if err := os.WriteFile(mod, []byte(src+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p.request("workspace/executeCommand", pair)
	p.response(-32602)
	if err := os.WriteFile(mod, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	p.request("workspace/executeCommand", pair)
	m := p.read()
	changes := m.Params.Edit.DocumentChanges
	if m.Method != "workspace/applyEdit" || len(changes) != 2 || string(changes[0].TextDocument.Version) != "1" || string(changes[1].TextDocument.Version) != "3" ||
		changes[0].TextDocument.URI != uri || changes[1].TextDocument.URI != strings.TrimSuffix(uri, "go.mod")+"go.sum" ||
		len(changes[1].Edits) != 1 || changes[1].Edits[0].NewText != newSum {
		t.Fatal(m)
	}
	p.send(object{"id": 43, "method": "workspace/executeCommand", "params": one})
	if busy := p.read(); busy.ID != 43 || busy.Error == nil {
		t.Fatalf("overlapping command accepted: %+v", busy)
	}
	p.send(object{"id": m.ID, "result": object{"applied": true}})
	p.response(0)
	p.request("workspace/executeCommand", pair)
	p.response(-32602)
	for _, test := range []struct {
		reply object
		code  int
	}{
		{object{"applied": false, "failureReason": "refused"}, -32803},
		{object{"applied": false, "failedChange": 0}, -32803},
		{object{"applied": true, "failedChange": 0}, -32803},
		{object{}, -32603},
		{nil, -32800},
	} {
		p.request("workspace/executeCommand", one)
		m = p.read()
		if m.Method != "workspace/applyEdit" || len(m.Params.Edit.DocumentChanges) != 1 {
			t.Fatal(m)
		}
		if test.reply == nil {
			p.send(object{"method": "$/cancelRequest", "params": object{"id": 42}})
			p.response(test.code)
			p.send(object{"id": m.ID, "result": object{"applied": false}})
		} else {
			p.send(object{"id": m.ID, "result": test.reply})
			p.response(test.code)
		}
	}
	p.stop()
	if readFile(t, mod) != src || readFile(t, sum) != oldSum {
		t.Fatal("server changed disk files")
	}
}

func TestPairProbe(t *testing.T) {
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	mod, sum := filepath.Join(dir, "go.mod"), filepath.Join(dir, "go.sum")
	src := readFile(t, "../../testdata/p0/go.mod")
	for path, content := range map[string]string{mod: src, sum: oldSum} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	uri := fileURI(mod)
	t.Run("reused_sum_version", func(t *testing.T) {
		t.Setenv("GOMOD_LSP_P0_DIR", dir)
		p := start(t, false)
		p.open(uri, src)
		sumURI := fileURI(sum)
		p.open(sumURI, oldSum)
		reopen := func() {
			p.send(object{"method": "textDocument/didClose", "params": query(sumURI)})
			p.open(sumURI, oldSum) // Winc restarts at version 1.
		}
		stale := p.pairCommand(uri)
		reopen()
		p.request("workspace/executeCommand", stale)
		p.response(-32602)

		p.change(sumURI, 2, "\n"+oldSum)
		p.change(sumURI, 3, oldSum)
		pair := p.pairCommand(uri)
		p.request("workspace/executeCommand", pair)
		m := p.read()
		if m.Method != "workspace/applyEdit" || len(m.Params.Edit.DocumentChanges) != 2 {
			t.Fatal(m)
		}
		reopen()
		p.change(sumURI, 2, "\n"+oldSum)
		p.change(sumURI, 3, "\n\n"+oldSum)
		p.send(object{"id": m.ID, "result": object{"applied": true}})
		p.response(-32803)
		p.request("workspace/executeCommand", pair)
		p.response(-32602)
		p.stop()
	})
	for _, tc := range []struct{ name, allowedDir string }{
		{"disabled", ""},
		{"different_directory", t.TempDir()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOMOD_LSP_P0_DIR", tc.allowedDir)
			p := start(t, false)
			p.open(uri, src)
			p.open(fileURI(sum), oldSum)
			actions := p.actions(uri, 5)
			if len(actions) != 1 {
				t.Fatal(actions)
			}
			// A caller can submit a command even when it is absent from the menu.
			var cmd params
			if err := json.Unmarshal(actions[0].Command, &cmd); err != nil {
				t.Fatal(err)
			}
			if cmd.Command != probeCommand || len(cmd.Arguments) != 1 || cmd.Arguments[0].Pair {
				t.Fatal(cmd)
			}
			cmd.Arguments[0].Pair = true
			p.request("workspace/executeCommand", object{"command": cmd.Command, "arguments": cmd.Arguments})
			p.response(-32602)
			p.stop()
		})
	}
	t.Run("cancel_after_dispatch", func(t *testing.T) {
		t.Setenv("GOMOD_LSP_P0_DIR", dir)
		p := start(t, false)
		p.open(uri, src)
		p.open(fileURI(sum), oldSum)
		actions := p.actions(uri, 5)
		if len(actions) != 2 {
			t.Fatal(actions)
		}
		pair := actions[1].Command
		p.request("workspace/executeCommand", pair)
		m := p.read()
		if m.Method != "workspace/applyEdit" || len(m.Params.Edit.DocumentChanges) != 2 {
			t.Fatal(m)
		}
		p.send(object{"method": "$/cancelRequest", "params": object{"id": 42}})
		p.response(-32800)
		// Cancellation cannot revoke an edit the client has already received.
		p.send(object{"id": m.ID, "result": object{"applied": true}})
		p.request("workspace/executeCommand", pair)
		p.response(-32602)
		if got := p.actions(uri, 5); len(got) != 1 {
			t.Fatal(got)
		}
		p.stop()
	})
	if readFile(t, mod) != src || readFile(t, sum) != oldSum {
		t.Fatal("probe wrote to disk")
	}
}

func TestSampleScope(t *testing.T) {
	p := start(t, false)
	src := readFile(t, "../../testdata/p0/go.mod")
	assertNoHint := func(uri, text string) {
		t.Helper()
		p.open(uri, text)
		var hints []object
		p.call("textDocument/inlayHint", query(uri), &hints)
		if len(hints) != 0 {
			t.Errorf("unexpected edit for %s: %s", uri, text)
		}
	}
	for _, uri := range []string{"file:///tmp/go.sum", "file:///tmp/a.go", "file:///tmp/other.mod", "file:///tmp/go.mod/", "untitled:go.mod", "file://host/share/go.mod"} {
		assertNoHint(uri, src)
	}
	uri := testModule(t, t.TempDir(), "scope")
	for _, bad := range []string{
		strings.Replace(src, "winc-p0", "prod", 1),
		strings.Replace(src, "// 保留注释 🧪 v0.41.0", "// indirect", 1),
		src + "\nreplace golang.org/x/mod => ../mod\n", src + "\ninvalid\n",
	} {
		assertNoHint(uri, bad)
	}
	p.stop()
}

func TestInvalidFrames(t *testing.T) {
	for _, frame := range []string{
		"Content-Length: 8388609\r\n\r\n", "Content-Length: 2\r\nContent-Length: 2\r\n\r\n{}",
		"Content-Length: 4\r\n\r\n{}", "Content-Length: 2\n\n{}", "\r\n{}",
		"Content-Length: 3\r\n\r\n\"\xff\"",
	} {
		var v any
		if err := (codec{}).ReadObject(bufio.NewReader(strings.NewReader(frame)), &v); err == nil {
			t.Errorf("accepted %q", frame)
		}
	}
}
