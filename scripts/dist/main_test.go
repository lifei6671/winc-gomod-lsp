package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/lsp"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
	"github.com/sourcegraph/jsonrpc2"
)

func TestPlugin(t *testing.T) {
	dir := "../../plugins/winc"
	files, err := pluginFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"go.sum", "go"}, {"--stdio", "--version"}, {`"gomod-lsp"`, `"../tool"`},
		{lsp.Version, "9.9.9"}, {`"contributes":`, `"icon":"../logo.png","contributes":`},
		{`"name":`, `"name":"shadow","name":`},
		{`"shell":`, `"sh\u0065ll":false,"shell":`},
		{`"shell": false`, `"shell": true`}, {"@" + version, "@latest"},
		{`"command": "${setting:server}"`, `"command": "gomod-lsp"`}, {"--version", "--stdio"},
		{`"install-server"`, `"missing"`}, {"${setting:server}", "another-server"},
		{"GOMOD_LSP_CHECK_INTERVAL", "BAD"}, {"GOMOD_LSP_PRERELEASE", "BAD"}, {"GOMOD_LSP_AUTO_CHECK", "PATH"}, {"GOMOD_LSP_CHECK_INDIRECT", "BAD"},
		{`"install",`, `"run",`}, {"~/go/bin/", "~/other/"}, {"inherit", "true"}, {"nameChars", "lineComments"},
		{`"args":["--stdio"]`, `"args":["--stdio","--auto-check=inherit"]`},
		{`"auto": "gomod-lsp"`, `"auto": "~/unsupported"`},
	} {
		data := strings.Replace(string(files["plugin.json"]), pair[0], pair[1], 1)
		if checkManifest([]byte(data)) == nil {
			t.Errorf("accepted change %v", pair)
		}
	}
	tmp := t.TempDir()
	for name, b := range files {
		if name != "LICENSE" {
			if err := os.WriteFile(filepath.Join(tmp, name), b, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := pluginFiles(tmp); !os.IsNotExist(err) {
		t.Fatalf("missing license: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "LICENSE"), bytes.Repeat([]byte("x"), 1<<20+1), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := pluginFiles(tmp); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("oversized license: %v", err)
	}
}

func TestMarketServerCompatibility(t *testing.T) {
	files, err := pluginFiles("../../plugins/winc")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Contributes struct {
			LanguageServers []struct {
				Command string
				Args    []string
				When    struct{ Settings map[string]string }
				Env     map[string]string
			}
		}
	}
	if err := json.Unmarshal(files["plugin.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	// v0.1.0 users already configure these through the process environment.
	// No inherited value may be replaced by an empty or literal "inherit".
	keys := map[string]string{
		"interval":   "GOMOD_LSP_CHECK_INTERVAL",
		"prerelease": "GOMOD_LSP_PRERELEASE",
		"autoCheck":  "GOMOD_LSP_AUTO_CHECK", "indirect": "GOMOD_LSP_CHECK_INDIRECT",
		"display": "GOMOD_LSP_DISPLAY_MODE", "changelog": "GOMOD_LSP_CHANGELOG",
	}
	seen := map[[6]string]bool{}
	for _, server := range manifest.Contributes.LanguageServers {
		s := server.When.Settings
		id := [6]string{s["autoCheck"], s["indirect"], s["display"], s["changelog"], s["prerelease"], s["interval"]}
		if seen[id] || server.Command != "${setting:server}" || !slices.Equal(server.Args, []string{"--stdio"}) {
			t.Fatalf("duplicate or incompatible server command: %+v", server)
		}
		seen[id] = true
		for key, env := range keys {
			value, set := server.Env[env]
			if set != (s[key] != "inherit") || set && value != s[key] {
				t.Fatalf("%s=%q: unexpected environment %v", key, s[key], server.Env)
			}
		}
	}
	if len(seen) != 3*3*4*3*4*5 {
		t.Fatalf("incomplete settings coverage: %d", len(seen))
	}
}

func TestPluginOnly(t *testing.T) {
	t.Chdir("../..")
	out := filepath.Join(t.TempDir(), "插件 包")
	if err := run(out, "", true); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(out); err != nil || len(entries) != 2 {
		t.Fatalf("expected only plugin and checksum: %v %v", entries, err)
	}
	name := pluginID + "-" + lsp.Version + ".zip"
	data, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(out, "SHA256SUMS"))
	if err != nil || string(sums) != fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name) {
		t.Fatalf("checksum mismatch: %q %v", sums, err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 4 {
		t.Fatal("unexpected plugin ZIP entries", len(z.File))
	}
	for _, file := range []string{"LICENSE", "README.md", "README.zh-CN.md", "plugin.json"} {
		want, err := os.ReadFile(filepath.Join("plugins/winc", file))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := fs.ReadFile(z, file); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s mismatch: %v", file, err)
		}
	}
}

func TestRefuseInvalidTagOrOverwrite(t *testing.T) {
	t.Chdir("../..")
	for _, tag := range []string{version + "-rc.1", "latest", "v1.2", lsp.Version} {
		if err := run(filepath.Join(t.TempDir(), "out"), tag, false); err == nil || !strings.Contains(err.Error(), "expected release tag") {
			t.Fatalf("tag %q: %v", tag, err)
		}
	}
	dir := t.TempDir()
	if err := run(dir, "", false); err == nil || !strings.Contains(err.Error(), "new output directory") {
		t.Fatalf("existing output directory: %v", err)
	}
}

func TestNativeArchive(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	docs, err := serverDocs()
	if err != nil {
		t.Fatal(err)
	}
	if string(docs["VERSION"]) != "v"+lsp.Version+"\n" {
		t.Fatalf("server archive version mismatch: %q", docs["VERSION"])
	}
	native := target{runtime.GOOS, runtime.GOARCH}
	var sums bytes.Buffer
	if err := serverArchive(dir, native, docs, &sums); err != nil {
		t.Fatal(err)
	}
	name := "gomod-lsp-" + version + "-" + native.os + "-" + native.arch + ".zip"
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if sums.String() != fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name) {
		t.Fatal("checksum mismatch")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != len(docs)+1 {
		t.Fatal("unexpected ZIP contents")
	}
	// Relative links in the bundled guides must work without a checkout.
	links := regexp.MustCompile(`\]\(([^)#\s]+)(?:#[^)]*)?\)`)
	for _, guide := range []string{"INSTALL.md", "CHANGELOG.md"} {
		for _, link := range links.FindAllSubmatch(docs[guide], -1) {
			target := string(link[1])
			if strings.HasPrefix(target, "https://") {
				continue
			}
			if b, err := fs.ReadFile(z, target); err != nil || len(b) == 0 {
				t.Errorf("%s: missing ZIP target %s", guide, target)
			}
		}
	}
	for name, want := range docs {
		if b, err := fs.ReadFile(z, name); err != nil || !bytes.Equal(b, want) {
			t.Fatalf("%s mismatch: %v", name, err)
		}
	}
	info, err := fs.Stat(z, native.binary())
	if err != nil || info.Mode().Perm() != 0755 {
		t.Fatalf("executable mode: %v, %v", info, err)
	}
	bin, err := fs.ReadFile(z, native.binary())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "中文 安装", native.binary())
	if err := os.Mkdir(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bin, info.Mode()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil || !strings.HasPrefix(string(out), "gomod-lsp "+lsp.Version+" ") ||
		!strings.HasSuffix(strings.TrimSpace(string(out)), native.os+"/"+native.arch) {
		t.Fatalf("version: %q %v", out, err)
	}
	t.Log(strings.TrimSpace(string(out)))
	for _, v := range []string{"0.3.601", "0.3.798", "0.3.798-p4.1", "0.3.799"} {
		smoke(t, ctx, path, v, true, true)
	}
	smoke(t, ctx, path, "0.3.798-p4.1", false, true)
	smoke(t, ctx, path, "0.3.798-p4.1", true, false)
	t.Run("legacy command migration", func(t *testing.T) { checkMigration(t, path) })
}

// Exercise the shipped executable. With auto-check off, a recognized dependency
// returns a status immediately, without starting Go or needing a module proxy.
func checkMigration(t *testing.T, path string) {
	type obj = map[string]any
	const text = testproxy.Text + "require example.com/other v0.1.0 // indirect\n"
	mod := testproxy.Module(t, text, "")
	root := filepath.ToSlash(mod.ModuleRoot)
	if runtime.GOOS == "windows" {
		root = "/" + root
	}
	base := (&url.URL{Scheme: "file", Path: root}).String()
	uri := base + "/go.mod"
	hover := func(id, line, col int) obj {
		return obj{"id": id, "method": "textDocument/hover", "params": obj{
			"textDocument": obj{"uri": uri}, "position": obj{"line": line, "character": col}}}
	}
	var in bytes.Buffer
	codec := jsonrpc2.VSCodeObjectCodec{}
	for _, msg := range []obj{
		{"id": 1, "method": "initialize", "params": obj{"rootUri": base, "capabilities": obj{}}},
		{"method": "initialized", "params": obj{}},
		{"method": "textDocument/didOpen", "params": obj{"textDocument": obj{"uri": uri, "version": 1, "text": text}}},
		hover(2, 4, 25), hover(3, 5, 27),
		{"id": 4, "method": "shutdown"}, {"method": "exit"},
	} {
		msg["jsonrpc"] = "2.0"
		if err := codec.WriteObject(&in, msg); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		flag, env string
		want      bool
	}{
		{"-check-indirect", "false", true}, {"--check-indirect", "false", true},
		{"-check-indirect=true", "false", true}, {"--check-indirect=true", "false", true},
		{"-check-indirect=false", "true", false}, {"--check-indirect=false", "true", false},
		{"", "true", true}, {"", "false", false},
	} {
		stdio := "--stdio"
		if strings.HasPrefix(tc.flag, "-check") {
			stdio = "-stdio"
		}
		t.Run(strings.TrimSpace(stdio+" "+tc.flag)+"/env="+tc.env, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, path, stdio)
			if tc.flag != "" {
				cmd.Args = append(cmd.Args, tc.flag)
			}
			cmd.Env = append(os.Environ(), "GOMOD_LSP_AUTO_CHECK=false", "GOMOD_LSP_CHECK_INDIRECT="+tc.env, "GOPROXY=off")
			cmd.Stdin = bytes.NewReader(in.Bytes())
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			reader := bufio.NewReader(bytes.NewReader(out))
			for id := 1; id <= 4; id++ {
				var reply struct {
					ID     int
					Error  *jsonrpc2.Error
					Result json.RawMessage
				}
				if err := codec.ReadObject(reader, &reply); err != nil || reply.ID != id || reply.Error != nil {
					t.Fatalf("reply %d: %+v, %v", id, reply, err)
				}
				switch {
				case id == 3 && !tc.want:
					if string(reply.Result) != "null" {
						t.Fatalf("disabled indirect dependency returned %s", reply.Result)
					}
				case id == 2 || id == 3:
					if !bytes.Contains(reply.Result, []byte("尚未检查")) {
						t.Fatalf("hover %d with auto-check disabled: %s", id, reply.Result)
					}
				}
			}
		})
	}
}

func smoke(t *testing.T, ctx context.Context, path, client string, apply, changes bool) {
	t.Helper()
	type obj = map[string]any
	codec := jsonrpc2.VSCodeObjectCodec{}
	var in bytes.Buffer
	for _, msg := range []obj{
		{"id": 1, "method": "initialize", "params": obj{
			"clientInfo":   obj{"name": "Winc", "version": client},
			"capabilities": obj{"workspace": obj{"applyEdit": apply, "workspaceEdit": obj{"documentChanges": changes}}},
		}},
		{"method": "initialized", "params": obj{}},
		{"id": 2, "method": "shutdown"},
		{"method": "exit"},
	} {
		msg["jsonrpc"] = "2.0"
		if err := codec.WriteObject(&in, msg); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, path, "--stdio")
	cmd.Stdin = &in
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(bytes.NewReader(data))
	var init struct {
		ID     int
		Result struct {
			ServerInfo   struct{ Version string }
			Capabilities struct {
				InlayHintProvider, HoverProvider bool
				ExecuteCommandProvider           struct{ Commands []string }
			}
		}
	}
	if err := codec.ReadObject(reader, &init); err != nil {
		t.Fatal(err)
	}
	c := init.Result.Capabilities
	commands := c.ExecuteCommandProvider.Commands
	allow := runtime.GOOS == "windows" && runtime.GOARCH == "amd64" && apply && changes && client == "0.3.798-p4.1"
	if init.ID != 1 || init.Result.ServerInfo.Version != lsp.Version || !c.InlayHintProvider || !c.HoverProvider ||
		!slices.Contains(commands, "gomod.refresh") || slices.Contains(commands, "gomod.upgradeDependency") != allow {
		t.Fatalf("client %s, apply=%t changes=%t: %+v", client, apply, changes, init)
	}
	var stop struct{ ID int }
	if err := codec.ReadObject(reader, &stop); err != nil || stop.ID != 2 {
		t.Fatalf("shutdown: %+v %v", stop, err)
	}
	if _, err := reader.ReadByte(); err == nil {
		t.Fatal("unexpected stdout after shutdown")
	}
	t.Logf("Winc %s apply=%t changes=%t upgrade=%t", client, apply, changes, allow)
}
