package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/lsp"
	"github.com/sourcegraph/jsonrpc2"
)

func TestPlugin(t *testing.T) {
	dir := "../../plugins/winc"
	files, err := pluginFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"go.sum", "go"}, {"--stdio", "--version"}, {"gomod-lsp", "../tool"},
		{lsp.Version, "9.9.9"}, {`"contributes":`, `"icon":"../logo.png","contributes":`},
		{`"name":`, `"name":"shadow","name":`},
		{`"kind":`, `"k\u0069nd":"shadow","kind":`},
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
