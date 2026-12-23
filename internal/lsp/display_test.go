package lsp

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

func (p *peer) diagnostics(uri string, n int) message {
	p.testing.Helper()
	m := p.read()
	if m.Method != "textDocument/publishDiagnostics" || m.Params.URI != uri || m.Params.Diagnostics == nil || len(m.Params.Diagnostics) != n {
		p.testing.Fatalf("expected %d diagnostics: %+v", n, m)
	}
	return m
}

func (p *peer) hoverAt(uri string, at position) string {
	p.testing.Helper()
	var hover struct{ Contents struct{ Value string } }
	p.call("textDocument/hover", object{"textDocument": object{"uri": uri}, "position": at}, &hover)
	return hover.Contents.Value
}

func displayEnv(t *testing.T, mode, indirect string) {
	t.Setenv("GOMOD_LSP_DISPLAY_MODE", mode)
	t.Setenv("GOMOD_LSP_CHECK_INDIRECT", indirect)
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	t.Setenv("GOMOD_LSP_CHANGELOG", "true")
}

func TestMissingGoWarning(t *testing.T) {
	for _, tc := range []struct{ mode, auto, module string }{
		{"inline", "true", "module example.com/demo"},
		{"wave", "false", "module (\n example.com/demo\n)"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			displayEnv(t, tc.mode, "false")
			t.Setenv("GOMOD_LSP_AUTO_CHECK", tc.auto)
			testproxy.Start(t, nil)
			src := "// 项目说明\r\n  " + tc.module + "\n\ngo 1.23\n\nrequire example.com/lib v1.0.0\n"
			s := testproxy.Module(t, src, testproxy.Sum)
			uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
			path := os.Getenv("PATH")
			t.Setenv("PATH", t.TempDir())
			p := startConfigured(t, false, object{})
			check := func() {
				p.open(uri, src)
				if tc.auto == "false" {
					actions := p.actions(uri, 0)
					p.call("workspace/executeCommand", actions[0].Command, nil)
				}
			}
			for i := 0; i < 2; i++ {
				check()
				if i == 0 {
					if m := p.read(); m.Method != "window/showMessage" || !strings.Contains(m.Params.Message, "PATH") {
						t.Fatal(m)
					}
				}
				item := p.diagnostics(uri, 1).Params.Diagnostics[0]
				want := span{Start: position{Line: 1, Character: 2}, End: position{Line: 1, Character: 8}}
				if item.Range != want || item.Severity != 2 || !strings.Contains(item.Message, "找不到 Go") {
					t.Fatal(item)
				}
				p.send(object{"method": "textDocument/didClose", "params": query(uri)})
				p.diagnostics(uri, 0)
			}
			if tc.mode == "wave" {
				t.Setenv("PATH", path)
				check()
				if item := p.diagnostics(uri, 1).Params.Diagnostics[0]; !strings.Contains(item.Message, "v1.2.0") {
					t.Fatal(item)
				}
			}
			p.stop()
		})
	}
}

func TestDisplayModes(t *testing.T) {
	displayEnv(t, "", "")
	var indirect, downloads atomic.Int32
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/other/@v/list") {
				indirect.Add(1)
			}
			if strings.HasSuffix(r.URL.Path, ".zip") {
				downloads.Add(1)
			}
			next.ServeHTTP(w, r)
		})
	})
	text := "module example.com/demo\r\n\r\ngo 1.23\r\n// 🧪\r\nrequire (\r\n\t\"example.com/lib\" \"v1.0.0\" // v1.0.0\r\n\texample.com/other v0.1.0 // indirect\r\n)\r\n"
	s := testproxy.Module(t, text, testproxy.Sum+otherSum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := startConfigured(t, true, object{})
	p.open(uri, text)
	m := p.diagnostics(uri, 1)
	item := m.Params.Diagnostics[0]
	if m.Params.Version != 1 || item.Severity != 3 || item.Source != "gomod-lsp" || !strings.Contains(item.Message, "v1.2.0") ||
		item.Range != (span{Start: position{Line: 5, Character: 20}, End: position{Line: 5, Character: 26}}) {
		t.Fatal(m)
	}
	p.refreshed()
	p.checkHint(uri, nil)
	if p.hoverAt(uri, position{Line: 6, Character: 20}) != "" || indirect.Load() != 0 || downloads.Load() != 0 {
		t.Fatal("indirect lookup or eager download")
	}
	commands := map[displayMode]json.RawMessage{}
	for _, a := range p.actions(uri, 0) {
		var cmd struct {
			Command   string
			Arguments []target
		}
		if err := json.Unmarshal(a.Command, &cmd); err != nil {
			t.Fatal(err)
		}
		if cmd.Command == displayCommand {
			commands[cmd.Arguments[0].Mode] = a.Command
		}
	}
	if len(commands) != 3 {
		t.Fatal(commands)
	}
	colors := p.tokens(uri)
	if len(colors) == 0 {
		t.Fatal("missing colors in wave mode")
	}
	for _, mode := range []displayMode{inline, both, wave} {
		p.request("workspace/executeCommand", commands[mode])
		if mode == inline {
			p.diagnostics(uri, 0)
		} else {
			p.diagnostics(uri, 1)
		}
		p.response(0)
		p.refreshed()
		if !slices.Equal(colors, p.tokens(uri)) {
			t.Fatal("display mode changed syntax colors", mode)
		}
		hints := p.hints(uri, span{End: position{Line: 10}})
		if mode == wave && len(hints) != 0 || mode != wave && (len(hints) != 1 || hints[0].TextEdits[0].NewText != `"v1.2.0"`) {
			t.Fatal(mode, hints)
		}
	}
	if downloads.Load() != 0 {
		t.Fatal("mode switch fetched archives")
	}
	p.change(uri, 2, "module (")
	p.diagnostics(uri, 0)
	p.request("workspace/executeCommand", commands[inline])
	p.response(-32602)
	p.refreshed()
	p.checkHint(uri, nil)
	p.stop()
}

func TestUntaggedIndirectDoesNotHideUpdates(t *testing.T) {
	displayEnv(t, "wave", "true")
	const pseudo = "v0.0.0-20240101000000-0123456789ab"
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/example.com/other/@v/list":
				w.WriteHeader(http.StatusOK) // No tags.
			case "/example.com/other/@latest", "/example.com/other/@v/" + pseudo + ".info":
				w.Write([]byte(`{"Version":"` + pseudo + `","Time":"2024-01-01T00:00:00Z"}`))
			case "/example.com/other/@v/" + pseudo + ".mod":
				w.Write([]byte("module example.com/other\n\ngo 1.20\n"))
			default:
				next.ServeHTTP(w, r)
			}
		})
	})
	src := testproxy.Text + "require example.com/other " + pseudo + " // indirect\n"
	s := testproxy.Module(t, src, testproxy.Sum+strings.Replace(otherSum, "v0.1.0", pseudo, 1))
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := startConfigured(t, false, object{})
	p.open(uri, src)
	item := p.diagnostics(uri, 1).Params.Diagnostics[0]
	if item.Range.Start.Line != 4 || !strings.Contains(item.Message, "v1.2.0") {
		t.Fatal(item)
	}
	if got := p.hoverAt(uri, position{Line: 5, Character: 27}); !strings.Contains(got, "无法确认更新") {
		t.Fatal(got)
	}
	p.stop()
}

func TestIndirectHoverAndSafety(t *testing.T) {
	displayEnv(t, "both", "true")
	testproxy.Start(t, nil)
	src := "module example.com/demo\n\ngo 1.23\n\nrequire example.com/other v0.1.0 // indirect\n"
	s := testproxy.Module(t, src, otherSum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	sum := fileURI(filepath.Join(s.ModuleRoot, "go.sum"))
	p := startConfigured(t, false, object{"clientInfo": object{"name": "Winc", "version": "0.3.1030"}, "rootUri": fileURI(s.ModuleRoot)})
	p.open(sum, otherSum)
	p.open(uri, src)
	m := p.diagnostics(uri, 1)
	at := m.Params.Diagnostics[0].Range.Start
	if len(p.actions(uri, 4)) != 1 || len(p.actions(sum, 0)) != 0 || p.hoverAt(sum, at) != "" {
		t.Fatal("unsafe action or sum participation")
	}
	hints := p.hints(uri, span{End: position{Line: 8}})
	if len(hints) != 1 || hints[0].Label != "↑ v0.2.0" {
		t.Fatal(hints)
	}
	got := p.hoverAt(uri, at)
	if strings.Contains(got, "加载中") {
		time.Sleep(time.Second)
		got = p.hoverAt(uri, at)
	}
	for _, want := range []string{"间接依赖", "当前版本 v0.1.0", "可更新至 v0.2.0", "升级类型 次版本", "发布时间 " + time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).Local().Format("2006-01-02 15:04 -07:00"), "新增批量查询接口", "修复空结果处理"} {
		if !strings.Contains(got, want) {
			t.Fatal(want, got)
		}
	}
	if strings.Contains(got, "可能不兼容") || strings.Contains(got, "Future") || strings.Contains(got, "Old") || p.hoverAt(uri, at) != got {
		t.Fatal(got)
	}
	p.request("workspace/executeCommand", object{"command": upgradeCommand, "arguments": []target{{URI: uri, Version: 1, Generation: 2, SumGeneration: 1, Path: "example.com/other", Declared: "v0.1.0", Candidate: "v0.2.0"}}})
	p.response(-32602)
	p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	p.diagnostics(uri, 0)
	p.stop()
	files, err := os.ReadDir(s.ModuleRoot)
	if err != nil || len(files) != 2 || readFile(t, filepath.Join(s.ModuleRoot, "go.mod")) != src || readFile(t, filepath.Join(s.ModuleRoot, "go.sum")) != otherSum {
		t.Fatal(files, err)
	}
}

func TestDisplayRefreshFailure(t *testing.T) {
	displayEnv(t, "wave", "false")
	testproxy.Start(t, nil)
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := startConfigured(t, false, object{})
	p.open(uri, s.Text())
	p.diagnostics(uri, 1)
	actions := p.actions(uri, 4)
	if len(actions) != 2 || !strings.Contains(string(actions[1].Command), refreshCommand) {
		t.Fatal(actions)
	}
	action := actions[1]
	testproxy.Write(t, s.ModuleRoot, "go.mod", s.Text()+"// external\n")
	p.request("workspace/executeCommand", action.Command)
	if msg := p.diagnostics(uri, 1).Params.Diagnostics[0].Message; !strings.Contains(msg, "刷新中") {
		t.Fatal(msg)
	}
	p.response(0)
	p.diagnostics(uri, 0)
	p.expectStatus(uri, "请保存")
	p.checkHint(uri, nil)
	p.stop()
}

func TestSlowNotes(t *testing.T) {
	displayEnv(t, "invalid", "false")
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, ".zip") {
				select {
				case started <- struct{}{}:
				default:
				}
				select {
				case <-r.Context().Done():
				case <-time.After(6 * time.Second):
					return
				}
				select {
				case cancelled <- struct{}{}:
				default:
				}
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := startConfigured(t, false, object{})
	p.open(uri, s.Text())
	m := p.diagnostics(uri, 1)
	p.send(object{"id": 11, "method": "textDocument/hover", "params": object{"textDocument": object{"uri": uri}, "position": m.Params.Diagnostics[0].Range.Start}})
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("no archive request")
	}
	p.request("textDocument/inlayHint", query(uri))
	first := p.read()
	second := p.read()
	if first.ID == 11 {
		first, second = second, first
	}
	if first.ID != 42 || string(first.Result) != "[]" || second.ID != 11 || !strings.Contains(string(second.Result), "加载中") {
		t.Fatal(first, second)
	}
	p.change(uri, 2, "invalid")
	p.diagnostics(uri, 0)
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("stale download still running")
	}
	p.stop()
}
