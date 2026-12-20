package lsp

import (
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

func slowProgressClient(t *testing.T, auto bool) (*peer, func(), func()) {
	t.Helper()
	displayEnv(t, "inline", "false")
	if !auto {
		t.Setenv("GOMOD_LSP_AUTO_CHECK", "false")
		t.Setenv("GOMOD_LSP_CHANGELOG", "false")
	}
	versions, notes := make(chan struct{}), make(chan struct{})
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var release chan struct{}
			switch {
			case strings.HasSuffix(r.URL.Path, "/list"):
				release = versions
			case strings.HasSuffix(r.URL.Path, ".zip"):
				release = notes
			}
			if release != nil {
				select {
				case <-r.Context().Done():
					return
				case <-release:
				}
			}
			next.ServeHTTP(w, r)
		})
	})
	unblock := sync.OnceFunc(func() { close(versions) })
	unblockNotes := sync.OnceFunc(func() { close(notes) })
	t.Cleanup(unblock)
	t.Cleanup(unblockNotes)
	return startClient(t, false, object{}, object{"workDoneProgress": true}), unblock, unblockNotes
}

func (p *peer) expectProgress(token, kind, title string) {
	p.testing.Helper()
	m := p.read()
	v := m.Params.Value
	if m.Method != "$/progress" || m.Params.Token != token || v.Kind != kind || v.Title != title || v.Percentage != nil {
		p.testing.Fatalf("expected %s %q %q, got %+v", kind, title, token, m)
	}
}

func (p *peer) beginProgress(title string) string {
	p.testing.Helper()
	m := p.read()
	if m.Method != "window/workDoneProgress/create" || m.Params.Token == "" {
		p.testing.Fatal(m)
	}
	p.send(object{"id": m.ID, "result": nil})
	p.expectProgress(m.Params.Token, "begin", title)
	return m.Params.Token
}

func TestProgressConcurrentClose(t *testing.T) {
	p, _, _ := slowProgressClient(t, true)
	open := func() (string, string) {
		mod := testproxy.Module(t, testproxy.Text, testproxy.Sum)
		uri := fileURI(filepath.Join(mod.ModuleRoot, "go.mod"))
		p.open(uri, mod.Text())
		return uri, p.beginProgress("正在检查依赖版本")
	}
	a, first := open()
	b, second := open()
	if first == second {
		t.Fatal("concurrent tasks shared a progress token")
	}
	p.send(object{"method": "textDocument/didClose", "params": object{"textDocument": object{"uri": b}}})
	p.expectProgress(second, "end", "")
	p.change(a, 2, "invalid")
	p.expectProgress(first, "end", "")
	p.stop()
}

func TestManualProgress(t *testing.T) {
	for _, mode := range []string{"accepted", "declined", "closed during create"} {
		t.Run(mode, func(t *testing.T) {
			p, unblock, _ := slowProgressClient(t, false)
			mod := testproxy.Module(t, testproxy.Text, testproxy.Sum)
			uri := fileURI(filepath.Join(mod.ModuleRoot, "go.mod"))
			p.open(uri, mod.Text())
			p.call("workspace/executeCommand", object{"command": refreshCommand, "arguments": []target{{URI: uri, Version: 1, Generation: 1}}}, nil)
			if mode == "accepted" {
				token := p.beginProgress("正在重新检查依赖版本")
				unblock()
				p.expectProgress(token, "end", "")
			} else {
				m := p.read()
				if m.Method != "window/workDoneProgress/create" {
					t.Fatal(m)
				}
				if mode == "closed during create" {
					p.send(object{"method": "textDocument/didClose", "params": object{"textDocument": object{"uri": uri}}})
					p.send(object{"id": m.ID, "result": nil})
					p.expectProgress(m.Params.Token, "end", "")
					p.stop()
					return
				}
				p.send(object{"id": m.ID, "error": object{"code": -32601, "message": "unsupported"}})
				unblock()
			}
			p.expectStatus(uri, "v1.2.0")
			p.stop()
		})
	}
}

func TestShutdownDrainsProgress(t *testing.T) {
	for _, mode := range []string{"active", "pending", "declined"} {
		t.Run(mode, func(t *testing.T) {
			p, _, _ := slowProgressClient(t, true)
			mod := testproxy.Module(t, testproxy.Text, testproxy.Sum)
			p.open(fileURI(filepath.Join(mod.ModuleRoot, "go.mod")), mod.Text())
			if mode == "active" {
				token := p.beginProgress("正在检查依赖版本")
				p.request("shutdown", nil)
				p.expectProgress(token, "end", "")
			} else {
				m := p.read()
				if m.Method != "window/workDoneProgress/create" {
					t.Fatal(m)
				}
				p.request("shutdown", nil)
				if mode == "pending" {
					p.send(object{"id": m.ID, "result": nil})
					p.expectProgress(m.Params.Token, "end", "")
				} else {
					p.send(object{"id": m.ID, "error": object{"code": -32601, "message": "unsupported"}})
				}
			}
			p.response(0)
			p.sendExit()
		})
	}
}

func TestProgressDuringSlowHover(t *testing.T) {
	p, versions, notes := slowProgressClient(t, true)
	mod := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	uri := fileURI(filepath.Join(mod.ModuleRoot, "go.mod"))
	p.open(uri, mod.Text())
	check := p.beginProgress("正在检查依赖版本")
	versions()
	p.expectProgress(check, "end", "")
	// Progress and result publication run on separate goroutines. Wait for
	// the version hint before starting a hover that needs its result.
	until := time.Now().Add(3 * time.Second)
	for len(p.hints(uri, span{End: position{Line: 5}})) == 0 {
		if time.Now().After(until) {
			t.Fatal("missing version hint")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The initial reply can finish before the archive download.
	p.request("textDocument/hover", object{"textDocument": object{"uri": uri}, "position": position{Line: 4, Character: 27}})
	token := p.beginProgress("正在获取更新日志")
	if result := string(p.response(0)); !strings.Contains(result, "加载中") || !strings.Contains(result, "切换悬停") {
		t.Fatal(result)
	}
	notes()
	p.expectProgress(token, "end", "")
	p.expectStatus(uri, "未找到该版本的日志")
	p.stop()
}
