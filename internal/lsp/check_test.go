package lsp

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
)

func TestStaleCandidateStatus(t *testing.T) {
	d := openDocument{report: update.Report{
		Results:   []update.Result{{State: update.Available, Candidate: "v1.2.0"}},
		CheckedAt: time.Now().Add(-time.Hour), ExpiresAt: time.Now().Add(-time.Minute),
	}}
	for _, state := range []struct {
		checking bool
		err      error
	}{
		{}, {true, nil}, {false, gocli.ErrProxy},
	} {
		d.checking = state.checking
		d.report.Err = state.err
		got := d.summary(0, time.Now())
		if strings.Contains(got, "可更新至") || !strings.Contains(got, "上次候选 v1.2.0（已过期）") {
			t.Fatal(got)
		}
	}
}

func (p *peer) status(uri string) string {
	p.testing.Helper()
	var hover struct{ Contents struct{ Value string } }
	p.call("textDocument/hover", object{"textDocument": object{"uri": uri}, "position": position{Line: 4, Character: 27}}, &hover)
	return hover.Contents.Value
}

func (p *peer) expectStatus(uri, want string) {
	p.testing.Helper()
	until := time.Now().Add(5 * time.Second)
	for {
		got := p.status(uri)
		if strings.Contains(got, want) {
			return
		}
		if time.Now().After(until) {
			p.testing.Fatalf("got %q, want %q", got, want)
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func TestAsyncCheckAndSave(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var requests atomic.Int32
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-release:
				next.ServeHTTP(w, r)
			case <-r.Context().Done():
			}
		})
	})
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	testproxy.Write(t, s.ModuleRoot, "go.work", "invalid")
	t.Setenv("GOWORK", "auto")
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := start(t, false)
	p.open(uri, s.Text())
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("CLI did not reach proxy")
	}
	if len(p.tokens(uri)) == 0 {
		t.Fatal("missing colors while the proxy is blocked")
	}
	p.checkHint(uri, nil)
	if got := p.status(uri); !strings.Contains(got, "正在检查") {
		t.Fatal(got)
	}
	close(release)
	p.expectStatus(uri, "可更新至 v1.2.0")
	if got := p.status(uri); !strings.Contains(got, "独立模块检查") || !strings.Contains(got, "已撤回") {
		t.Fatal(got)
	}
	actions := p.actions(uri, 4)
	if len(actions) != 1 {
		t.Fatal(actions)
	}
	n := requests.Load()
	p.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": uri}}})
	p.expectStatus(uri, "可更新至 v1.2.0")
	if requests.Load() != n {
		t.Fatal("cache miss")
	}
	p.request("workspace/executeCommand", actions[0].Command)
	p.response(-32602)
	text := strings.Replace(testproxy.Text, "v1.0.0", "v1.2.0", 1)
	p.change(uri, 2, text)
	p.expectStatus(uri, "请保存")
	if requests.Load() != n {
		t.Fatal("queried dirty text")
	}
	testproxy.Write(t, s.ModuleRoot, "go.mod", text)
	testproxy.Write(t, s.ModuleRoot, "go.sum", strings.Replace(testproxy.Sum, "v1.0.0", "v1.2.0", 1))
	p.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": uri}}})
	p.expectStatus(uri, "未发现可用更新")
	p.checkHint(uri, nil)
	if requests.Load() == n {
		t.Fatal("save did not recheck")
	}
	p.stop()
}

func TestManualRefreshAndFailure(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "false")
	var requests atomic.Int32
	testproxy.Start(t, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			http.Error(w, "private-secret", http.StatusServiceUnavailable)
		})
	})
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	p := start(t, true)
	p.open(uri, s.Text())
	if got := p.status(uri); !strings.Contains(got, "尚未检查") {
		t.Fatal(got)
	}
	actions := p.actions(uri, 4)
	if len(actions) != 1 || requests.Load() != 0 {
		t.Fatal(actions)
	}
	p.call("workspace/executeCommand", actions[0].Command, nil)
	refresh := p.read()
	if refresh.Method != "workspace/inlayHint/refresh" {
		t.Fatal(refresh)
	}
	p.send(object{"id": refresh.ID, "result": nil})
	if status := p.status(uri); !strings.Contains(status, "PROXY_ERROR") || strings.Contains(status, "private-secret") {
		t.Fatal(status)
	}
	p.checkHint(uri, nil)
	p.stop()
}

func TestCloseAndShutdownDuringQuery(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	started := make(chan struct{}, 20)
	testproxy.Start(t, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-r.Context().Done()
		})
	})
	p := start(t, false)
	var dirs []string
	for range 10 {
		s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
		dirs = append(dirs, s.ModuleRoot)
		p.open(fileURI(filepath.Join(s.ModuleRoot, "go.mod")), s.Text())
	}
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("no live process")
	}
	for _, dir := range dirs[:9] {
		uri := fileURI(filepath.Join(dir, "go.mod"))
		p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	}
	p.stop()
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 2 {
			t.Fatal(entries, err)
		}
	}
}
