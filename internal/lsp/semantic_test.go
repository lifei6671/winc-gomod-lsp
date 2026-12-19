package lsp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
)

func (p *peer) tokens(uri string) []uint32 {
	p.testing.Helper()
	var result struct{ Data []uint32 }
	p.call("textDocument/semanticTokens/full", object{"textDocument": object{"uri": uri}}, &result)
	if result.Data == nil || len(result.Data)%5 != 0 {
		p.testing.Fatal("invalid token array", result)
	}
	return result.Data
}

// Decode the wire format against the original text, including quotes and CRLF.
func colored(t *testing.T, src, encoding string, data []uint32) []string {
	t.Helper()
	s, err := (document.File{}).Snapshot(src, 1, 1, encoding)
	if err != nil {
		t.Fatal(err)
	}
	var at position
	var out []string
	last := 0
	for len(data) != 0 {
		if data[0] != 0 {
			at.Line += int(data[0])
			at.Character = 0
		}
		at.Character += int(data[1])
		start, err := s.Offset(at)
		end, errEnd := s.Offset(position{Line: at.Line, Character: at.Character + int(data[2])})
		if err != nil || errEnd != nil || start < last || start >= end || data[3] >= uint32(len(semanticTypes)) || data[4] != 0 {
			t.Fatalf("invalid token %v at %+v", data[:5], at)
		}
		out = append(out, semanticTypes[data[3]]+":"+src[start:end])
		last = end
		data = data[5:]
	}
	return out
}

func TestSemanticTokens(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "false")
	const src = `module example.com/app
go 1.26.0
toolchain go1.26.1
// 中文 🧪
require ( // dependencies
	"example.com/\x61"v1.2.0-beta.14// indirect
	example.com/sdk/v2 "v2.3.4" // v2.3.4
	example.com/legacy v2.0.0+incompatible
	example.com/snapshot v0.0.0-20240203123456-0123456789ab
)
replace (
	example.com/lib => "../🧪 本地//lib" // 说明
	example.com/b v1.2.3 => example.com/fork v1.2.4
)
exclude example.com/sdk/v2 v2.2.0
retract [v1.0.0,v1.1.0] // 旧版本
tool example.com/cli
ignore ./tmp
godebug default=go1.25`
	want := []string{
		"keyword:module", "string:example.com/app",
		"keyword:go", "number:1.26.0", "keyword:toolchain", "number:go1.26.1",
		"comment:// 中文 🧪", "keyword:require", "comment:// dependencies",
		`string:"example.com/\x61"`, "number:v1.2.0-beta.14", "comment:// indirect",
		"string:example.com/sdk/v2", `number:"v2.3.4"`, "comment:// v2.3.4",
		"string:example.com/legacy", "number:v2.0.0+incompatible",
		"string:example.com/snapshot", "number:v0.0.0-20240203123456-0123456789ab",
		"keyword:replace", "string:example.com/lib", `string:"../🧪 本地//lib"`, "comment:// 说明",
		"string:example.com/b", "number:v1.2.3", "string:example.com/fork", "number:v1.2.4",
		"keyword:exclude", "string:example.com/sdk/v2", "number:v2.2.0",
		"keyword:retract", "number:v1.0.0", "number:v1.1.0", "comment:// 旧版本",
		"keyword:tool", "string:example.com/cli", "keyword:ignore", "string:./tmp",
		"keyword:godebug", "number:go1.25",
	}
	for _, enc := range []string{document.UTF16, document.UTF32} {
		t.Run(enc, func(t *testing.T) {
			p := start(t, enc == document.UTF32)
			uri := testModule(t, t.TempDir(), "模块")
			p.open(uri, src)
			for i, eol := range []string{"\n", "\r\n"} {
				text := strings.ReplaceAll(src, "\n", eol)
				if i > 0 {
					p.change(uri, i+1, text)
				}
				if got := colored(t, text, enc, p.tokens(uri)); !slices.Equal(got, want) {
					t.Fatalf("got %q, want %q", got, want)
				}
			}
			p.stop()
		})
	}
}

func TestSemanticEditingAndIsolation(t *testing.T) {
	t.Setenv("GOMOD_LSP_AUTO_CHECK", "false")
	root := t.TempDir()
	uri := testModule(t, root, "app")
	p := start(t, false)
	for _, name := range []string{"go.sum", "other.go"} {
		file := filepath.Join(root, "app", name)
		if err := os.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
		p.open(fileURI(file), "module example.com/hidden")
		if len(p.tokens(fileURI(file))) != 0 {
			t.Fatal("tokens for", name)
		}
	}
	p.open(uri, "module old")
	const incomplete = "module new\nrequire (\n a/b v1.2\n \"unfinished"
	p.change(uri, 3, incomplete)
	p.change(uri, 2, "module stale")
	want := []string{"keyword:module", "string:new", "keyword:require", "string:a/b", "number:v1.2"}
	if got := colored(t, incomplete, document.UTF16, p.tokens(uri)); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	if len(p.actions(uri, 0)) != 0 {
		t.Fatal("incomplete text authorized actions")
	}
	p.change(uri, 4, "")
	if len(p.tokens(uri)) != 0 {
		t.Fatal("tokens after clearing")
	}
	p.change(uri, 5, "module repaired")
	if len(p.tokens(uri)) != 10 {
		t.Fatal("missing repaired colors")
	}
	p.send(object{"method": "textDocument/didClose", "params": query(uri)})
	if len(p.tokens(uri)) != 0 {
		t.Fatal("tokens after close")
	}
	p.stop()
}
