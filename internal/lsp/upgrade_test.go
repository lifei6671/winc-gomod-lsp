package lsp

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

func TestUpgradeCapabilities(t *testing.T) {
	for _, apply := range []bool{false, true} {
		for _, changes := range []bool{false, true} {
			var s server
			var init initializeParams
			init.Capabilities.Workspace.ApplyEdit = apply
			init.Capabilities.Workspace.WorkspaceEdit.DocumentChanges = changes
			caps := s.initialize(init)["capabilities"].(object)
			commands := caps["executeCommandProvider"].(object)["commands"].([]string)
			want := apply && changes
			if slices.Contains(commands, upgradeCommand) != want || (s.upgrades != nil) != want || !slices.Contains(commands, refreshCommand) {
				t.Errorf("applyEdit=%t documentChanges=%t commands=%v", apply, changes, commands)
			}
		}
	}
}

func upgradePeer(t *testing.T, wrap func(http.Handler) http.Handler) (*peer, string, string, string, json.RawMessage) {
	t.Helper()
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
	testproxy.Start(t, wrap)
	t.Setenv("GOWORK", "auto")
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	dir := s.ModuleRoot
	mod, sum := fileURI(filepath.Join(dir, "go.mod")), fileURI(filepath.Join(dir, "go.sum"))
	p := startWithRoots(t, false, object{"clientInfo": object{"name": "Winc", "version": "0.3.1030"}, "rootUri": fileURI(dir)})
	p.open(mod, testproxy.Text)
	p.expectStatus(mod, "可更新至 v1.2.0")
	closed := p.actions(mod, 4)
	if len(closed) != 2 || !strings.Contains(string(closed[0].Command), upgradeCommand) {
		t.Fatal("missing upgrade with closed go.sum", closed)
	}
	p.open(sum, testproxy.Sum)
	p.request("workspace/executeCommand", closed[0].Command)
	p.response(-32602)
	actions := p.actions(mod, 4)
	if len(actions) != 2 || !strings.Contains(string(actions[0].Command), upgradeCommand) || len(p.actions(mod, 2)) != 1 {
		t.Fatalf("actions=%s", actions)
	}
	return p, dir, mod, sum, actions[0].Command
}

func (p *peer) upgradeResult(code int, want string) {
	p.testing.Helper()
	msg := p.read()
	if msg.Method != "window/showMessage" || !strings.Contains(msg.Params.Message, want) {
		p.testing.Fatalf("%+v", msg)
	}
	p.response(code)
}

func TestUpgrade(t *testing.T) {
	for _, mode := range []string{"ackFirst", "syncFirst", "reject", "partial", "closed", "reopened", "cancel", "wrongText", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			p, dir, mod, sum, command := upgradePeer(t, nil)
			p.request("workspace/executeCommand", command)
			m := p.read()
			ch := m.Params.Edit.DocumentChanges
			if m.Method != "workspace/applyEdit" || len(ch) != 2 || ch[0].TextDocument.URI != mod || ch[1].TextDocument.URI != sum {
				t.Fatalf("%+v", m)
			}
			for _, change := range ch {
				if string(change.TextDocument.Version) != "1" || len(change.Edits) != 1 {
					t.Fatal(change)
				}
			}
			newMod, newSum := ch[0].Edits[0].NewText, ch[1].Edits[0].NewText
			if !strings.Contains(newMod, "v1.2.0") || !strings.Contains(newSum, "v1.2.0 h1:") {
				t.Fatal(newMod, newSum)
			}
			ack := object{"id": m.ID, "result": object{"applied": true}}
			switch mode {
			case "ackFirst", "syncFirst":
				if mode == "ackFirst" {
					p.send(ack)
				}
				p.change(sum, 2, newSum)
				p.change(mod, 3, newMod)
				if mode == "syncFirst" {
					p.send(ack)
				}
				p.upgradeResult(0, "保存")
				if got := p.status(mod); !strings.Contains(got, saveReminder) {
					t.Fatal("missing reminder", got)
				}
				p.request("workspace/executeCommand", command)
				p.response(-32602)
			case "reject":
				p.send(object{"id": m.ID, "result": object{"applied": false}})
				p.upgradeResult(-32803, "拒绝")
			case "partial":
				p.change(mod, 2, newMod)
				p.send(object{"id": m.ID, "result": object{"applied": true, "failedChange": 1}})
				p.upgradeResult(-32803, "核对")
			case "closed":
				p.send(object{"method": "textDocument/didClose", "params": query(sum)})
				p.upgradeResult(-32803, "核对")
			case "reopened":
				p.send(object{"method": "textDocument/didClose", "params": query(sum)})
				p.open(sum, testproxy.Sum)
				p.change(sum, 2, newSum)
				p.change(mod, 2, newMod)
				p.send(ack)
				p.upgradeResult(-32803, "核对")
			case "cancel":
				p.send(object{"method": "$/cancelRequest", "params": object{"id": 42}})
				p.upgradeResult(-32800, "核对")
				p.send(ack)
			case "wrongText":
				p.send(ack)
				p.change(sum, 2, "\n"+testproxy.Sum)
				p.upgradeResult(-32803, "核对")
			case "timeout":
				p.send(ack)
				p.change(mod, 2, newMod)
				p.upgradeResult(-32803, "核对")
			}
			if readFile(t, filepath.Join(dir, "go.mod")) != testproxy.Text || readFile(t, filepath.Join(dir, "go.sum")) != testproxy.Sum {
				t.Fatal("real files changed")
			}
			p.stop()
		})
	}
}

func TestUpgradeGuards(t *testing.T) {
	p, dir, mod, sum, cmd := upgradePeer(t, nil)
	var args params
	if err := json.Unmarshal(cmd, &args); err != nil {
		t.Fatal(err)
	}
	bad := args.Arguments[0]
	bad.Candidate = "v1.3.0"
	p.request("workspace/executeCommand", object{"command": upgradeCommand, "arguments": []target{bad}})
	p.response(-32602)
	p.change(sum, 2, "\n"+testproxy.Sum)
	if len(p.actions(mod, 4)) != 1 {
		t.Fatal("dirty sum")
	}
	p.change(sum, 3, testproxy.Sum)
	p.request("workspace/executeCommand", cmd)
	p.response(-32602)
	fresh := p.actions(mod, 4)[0].Command
	testproxy.Write(t, dir, "go.sum", testproxy.Sum+"\n")
	p.request("workspace/executeCommand", fresh)
	p.upgradeResult(-32803, "变化")
	if err := os.Remove(filepath.Join(dir, "go.sum")); err != nil {
		t.Fatal(err)
	}
	p.request("workspace/executeCommand", fresh)
	p.upgradeResult(-32803, "变化")
	p.stop()
	testproxy.Write(t, dir, "go.sum", testproxy.Sum)
	old := startWithRoots(t, false, object{"clientInfo": object{"name": "Winc", "version": "0.3.798"}})
	old.open(mod, testproxy.Text)
	old.open(sum, testproxy.Sum)
	old.expectStatus(mod, "可更新")
	if actions := old.actions(mod, 4); len(actions) != 2 || !strings.Contains(string(actions[0].Command), upgradeCommand) {
		t.Fatal("version gate still active", actions)
	}
	old.send(object{"method": "textDocument/didSave", "params": object{"textDocument": object{"uri": sum}, "text": "mismatch"}})
	if actions := old.actions(mod, 4); len(actions) != 1 || !strings.Contains(string(actions[0].Command), refreshCommand) {
		t.Fatal("invalidated sum treated as unopened", actions)
	}
	old.request("workspace/executeCommand", cmd)
	old.response(-32602)
	old.stop()
}

func TestUpgradeDuringGet(t *testing.T) {
	for _, mode := range []string{"cancel", "edit", "disk", "workspace", "proxy"} {
		t.Run(mode, func(t *testing.T) {
			started := make(chan struct{}, 1)
			release := make(chan struct{})
			defer func() {
				select {
				case <-release:
				default:
					close(release)
				}
			}()
			p, dir, mod, sum, cmd := upgradePeer(t, func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasSuffix(r.URL.Path, "v1.2.0.zip") {
						select {
						case started <- struct{}{}:
						default:
						}
						select {
						case <-r.Context().Done():
							return
						case <-release:
						}
						if mode == "proxy" {
							http.Error(w, "unavailable", http.StatusBadGateway)
							return
						}
					}
					next.ServeHTTP(w, r)
				})
			})
			p.request("workspace/executeCommand", cmd)
			select {
			case <-started:
			case <-time.After(4 * time.Second):
				t.Fatal("solver did not reach proxy")
			}
			p.send(object{"method": "workspace/executeCommand", "id": 43, "params": cmd})
			if m := p.read(); m.ID != 43 || m.Error == nil || m.Error.Code != -32602 {
				t.Fatal("concurrent upgrade", m)
			}
			p.send(object{"method": "textDocument/hover", "id": 44, "params": object{"textDocument": object{"uri": mod}, "position": position{Line: 4, Character: 27}}})
			if m := p.read(); m.ID != 44 || m.Error != nil || !strings.Contains(string(m.Result), "v1.2.0") {
				t.Fatal("blocked hover", m)
			}
			switch mode {
			case "cancel":
				p.send(object{"method": "$/cancelRequest", "params": object{"id": 42}})
				p.upgradeResult(-32800, "取消")
			case "edit":
				p.change(sum, 2, "\n"+testproxy.Sum)
				p.upgradeResult(-32803, "变化")
			case "disk":
				testproxy.Write(t, dir, "go.mod", testproxy.Text+"// external")
				close(release)
				p.upgradeResult(-32803, "变化")
				if !strings.HasSuffix(readFile(t, filepath.Join(dir, "go.mod")), "// external") {
					t.Fatal("external change lost")
				}
			case "workspace":
				testproxy.Write(t, dir, "go.work", "go 1.23\nuse .\n")
				close(release)
				p.upgradeResult(-32803, "变化")
			case "proxy":
				close(release)
				p.upgradeResult(-32803, "失败")
			}
			files, err := filepath.Glob(filepath.Join(dir, ".gomod-lsp-*"))
			if err != nil || len(files) > 0 {
				t.Fatal("cleanup", files, err)
			}
			p.stop()
		})
	}
}

func TestUpgradeUnchangedSum(t *testing.T) {
	p, dir, mod, sum, cmd := upgradePeer(t, nil)
	// Prepopulate the checksums using the actual local proxy result.
	p.request("workspace/executeCommand", cmd)
	first := p.read()
	if first.Method != "workspace/applyEdit" || len(first.Params.Edit.DocumentChanges) != 2 {
		t.Fatal(first)
	}
	cached := first.Params.Edit.DocumentChanges[1].Edits[0].NewText
	p.send(object{"id": first.ID, "result": object{"applied": false}})
	p.upgradeResult(-32803, "核对")
	testproxy.Write(t, dir, "go.sum", cached)
	p.change(sum, 7, cached)
	p.send(object{"method": "textDocument/didSave", "params": query(mod)})
	p.expectStatus(mod, "可更新")
	actions := p.actions(mod, 4)
	if len(actions) != 2 {
		t.Fatal("no new action")
	}
	p.request("workspace/executeCommand", actions[0].Command)
	m := p.read()
	edits := m.Params.Edit.DocumentChanges
	if len(edits) != 2 || edits[1].TextDocument.URI != sum || string(edits[1].TextDocument.Version) != "7" ||
		edits[1].Edits == nil || len(edits[1].Edits) != 0 {
		t.Fatalf("expected a version check without changes, got %+v", edits)
	}
	p.change(mod, 8, edits[0].Edits[0].NewText)
	p.send(object{"id": m.ID, "result": object{"applied": true}})
	p.upgradeResult(0, "保存")
	p.stop()

	// With those checksums already on disk, leave a closed go.sum closed.
	closed := start(t, false)
	closed.open(mod, testproxy.Text)
	closed.expectStatus(mod, "可更新")
	closed.request("workspace/executeCommand", closed.actions(mod, 4)[0].Command)
	only := closed.read()
	edits = only.Params.Edit.DocumentChanges
	if only.Method != "workspace/applyEdit" || len(edits) != 1 || edits[0].TextDocument.URI != mod {
		t.Fatal(only)
	}
	closed.change(mod, 2, edits[0].Edits[0].NewText)
	closed.send(object{"id": only.ID, "result": object{"applied": true}})
	closed.upgradeResult(0, "保存")
	closed.stop()
}

func TestExpiredUpgradeCommand(t *testing.T) {
	displayEnv(t, "inline", "false")
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "false")
	t.Setenv("GOMOD_LSP_CHANGELOG", "false")
	testproxy.Start(t, nil)
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	mod := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
	sum := fileURI(filepath.Join(s.ModuleRoot, "go.sum"))
	p := startClientInterval(t, true, object{"clientInfo": object{"name": "Winc", "version": "0.3.1030"}, "rootUri": fileURI(s.ModuleRoot)}, nil, time.Second)
	p.open(mod, s.Text())
	p.open(sum, testproxy.Sum)
	p.call("workspace/executeCommand", p.actions(mod, 4)[0].Command, nil)
	p.refreshed()
	active := p.actions(mod, 4)
	if len(active) != 2 || !strings.Contains(string(active[0].Command), upgradeCommand) {
		t.Fatal(active)
	}
	p.refreshed()
	if actions := p.actions(mod, 4); len(actions) != 1 || strings.Contains(string(actions[0].Command), upgradeCommand) {
		t.Fatal(actions)
	}
	p.request("workspace/executeCommand", active[0].Command)
	p.response(-32602)
	p.stop()
}

func TestUpgradeUnopenedSum(t *testing.T) {
	for _, mode := range []string{"apply", "dirty", "reject", "disk"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("GOMOD_LSP_AUTO_CHECK", "true")
			t.Setenv("GOMOD_LSP_PRERELEASE", "auto")
			testproxy.Start(t, nil)
			const from, to = "v1.4.0-beta.14", "v1.4.0-beta.15"
			src := strings.ReplaceAll(testproxy.Text, "v1.0.0", from)
			checksums := strings.ReplaceAll(testproxy.Sum, "v1.0.0", from)
			dir := testproxy.Module(t, src, checksums).ModuleRoot
			mod, sum := fileURI(filepath.Join(dir, "go.mod")), fileURI(filepath.Join(dir, "go.sum"))
			// Stock Winc does not send clientInfo.
			p := startWithRoots(t, false, object{"rootUri": fileURI(dir)})
			p.open(mod, src)
			p.expectStatus(mod, "可更新至 "+to)
			actions := p.actions(mod, 4)
			if len(actions) != 2 || !strings.Contains(string(actions[0].Command), "升级到 "+to) ||
				!strings.Contains(string(actions[1].Command), refreshCommand) {
				t.Fatal(actions)
			}
			if mode == "disk" {
				checksums += "\n"
				testproxy.Write(t, dir, "go.sum", checksums)
			}
			p.request("workspace/executeCommand", actions[0].Command)
			if mode == "disk" {
				p.upgradeResult(-32803, "变化")
			} else {
				m := p.read()
				ch := m.Params.Edit.DocumentChanges
				if m.Method != "workspace/applyEdit" || len(ch) != 2 || ch[0].TextDocument.URI != mod ||
					string(ch[0].TextDocument.Version) != "1" || ch[1].TextDocument.URI != sum ||
					string(ch[1].TextDocument.Version) != "null" || len(ch[0].Edits) != 1 || len(ch[1].Edits) != 1 {
					t.Fatal(m)
				}
				proposed := ch[1].Edits[0]
				if proposed.Range != (span{End: position{Line: 1}}) || !strings.Contains(proposed.NewText, to+" h1:") ||
					!strings.Contains(ch[0].Edits[0].NewText, to) {
					t.Fatal(ch)
				}
				p.send(object{"id": m.ID, "result": object{"applied": mode != "reject"}})
				switch mode {
				case "apply":
					p.change(mod, 2, ch[0].Edits[0].NewText)
					p.open(sum, proposed.NewText)
					p.upgradeResult(0, "保存")
				case "dirty":
					p.open(sum, "\n"+checksums)
					p.upgradeResult(-32803, "核对")
				case "reject":
					p.upgradeResult(-32803, "拒绝")
				}
			}
			p.stop()
			if readFile(t, filepath.Join(dir, "go.mod")) != src || readFile(t, filepath.Join(dir, "go.sum")) != checksums {
				t.Fatal("upgrade wrote original files")
			}
		})
	}
}
