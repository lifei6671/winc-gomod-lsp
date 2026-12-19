// Package testproxy provides an isolated environment for real go list tests.
package testproxy

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
)

const Text = "module example.com/demo\n\ngo 1.23\n\nrequire example.com/lib v1.0.0\n"
const Sum = "example.com/lib v1.0.0/go.mod h1:AhEHES9DrCB9xHcHc7+OtNtUEuN0z4wvrrUCNMTrrdo=\n"

func Start(t *testing.T, wrap func(http.Handler) http.Handler) {
	t.Helper()
	var handler http.Handler = http.FileServer(http.Dir("../../testdata/proxy"))
	if wrap != nil {
		handler = wrap(handler)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	for k, v := range map[string]string{
		"GOPROXY": server.URL, "GOPRIVATE": "", "GONOPROXY": "none", "GOSUMDB": "off",
		// Keep extracted modules removable by t.TempDir on Unix.
		"GOENV": "off", "GOFLAGS": "-modcacherw", "GOMODCACHE": t.TempDir(), "GOWORK": "off", "GO111MODULE": "on",
		"GOVCS": "*:off", "GOTOOLCHAIN": "local",
	} {
		t.Setenv(k, v)
	}
}

func Write(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func Module(t *testing.T, text, sum string) document.Snapshot {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "模块 with spaces")
	Write(t, dir, "go.mod", text)
	if sum != "" {
		Write(t, dir, "go.sum", sum)
	}
	s, err := (document.File{ModuleRoot: dir}).Snapshot(text, 1, 1, document.UTF16)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
