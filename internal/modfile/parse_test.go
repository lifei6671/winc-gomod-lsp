package modfile

import (
	"os"
	"strings"
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
)

func TestMixedModule(t *testing.T) {
	src, err := os.ReadFile("../../testdata/modules/mixed/go.mod")
	if err != nil {
		t.Fatal(err)
	}
	lf := strings.ReplaceAll(string(src), "\r\n", "\n")
	for _, eol := range []string{"\n", "\r\n"} {
		text := strings.ReplaceAll(lf, "\n", eol)
		f, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if f.Module != "example.com/mixed" || f.Go != "1.25.0" || f.Toolchain != "go1.26.0" {
			t.Fatal(f)
		}
		if len(f.Replace) != 2 || f.Replace[0].New.Path != "../本地 库" || f.Replace[0].New.Version != "" || f.Replace[1].New.Path != "example.com/fork" || f.Replace[1].New.Version != "v1.2.4" {
			t.Fatal(f.Replace)
		}
		if !f.Replaced("example.com/a", "v1.9.0") || !f.Replaced("example.com/b", "v1.2.3") || f.Replaced("example.com/b", "v1.2.4") || f.Replaced("example.com/unrelated", "v1.2.3") {
			t.Fatal("replacement scope")
		}
		if len(f.Exclude) != 2 || !f.Excluded("example.com/a", "v1.2.4") || f.Excluded("example.com/a", "v1.2.3") || f.Excluded("example.com/b", "v1.2.4") {
			t.Fatal(f.Exclude)
		}
		want := []struct {
			path, raw, canonical string
			line                 int
		}{
			{"a", "v1.2.3", "v1.2.3", 6},
			{"b", `"v1.2.3"`, "v1.2.3", 8},
			{"legacy", "v2.0.0+incompatible", "v2.0.0+incompatible", 9},
			{"sdk/v2", "v2.1.0-rc.1", "v2.1.0-rc.1", 10},
			{"snapshot", "v0.0.0-20240203123456-0123456789ab", "v0.0.0-20240203123456-0123456789ab", 11},
			{"short", "v1.2", "v1.2.0", 12},
			{"build", "v1.2.0+build.7", "v1.2.0", 13},
		}
		if len(f.Require) != len(want) {
			t.Fatal(f.Require)
		}
		lines := strings.Split(text, eol)
		s, err := (document.File{}).Snapshot(text, 1, 1, document.UTF16)
		if err != nil {
			t.Fatal(err)
		}
		for i, w := range want {
			d := f.Require[i]
			if d.Path != "example.com/"+w.path || d.Declared != strings.Trim(w.raw, "\"") || d.Canonical != w.canonical || d.Indirect != (i == 1) || text[d.VersionStart:d.VersionEnd] != w.raw {
				t.Fatalf("dep %d = %+v", i, d)
			}
			r, err := s.Range(d.VersionStart, d.VersionEnd)
			col := strings.Index(lines[w.line], w.raw)
			if err != nil || r.Start.Line != w.line || r.End.Line != w.line || r.Start.Character != col || r.End.Character != col+len(w.raw) {
				t.Fatalf("%s: %+v %v", w.path, r, err)
			}
			// Replacing one occurrence must preserve every other byte, including repeated comments.
			expected := append([]string(nil), lines...)
			expected[w.line] = strings.Replace(expected[w.line], w.raw, "NEW", 1)
			if text[:d.VersionStart]+"NEW"+text[d.VersionEnd:] != strings.Join(expected, eol) {
				t.Error("wrong token", d)
			}
		}
	}
}

func TestOriginalVersionSpelling(t *testing.T) {
	for _, line := range []string{
		`require "example.com/p"v1.2.3`,
		"require\t\"example.com/p\"\t\"\\x761.2.3\"// v1.2.3",
		"require example.com/p   v1.2.3   // v1.2.3",
	} {
		text := "module demo\n" + line
		f, err := Parse(text)
		if err != nil || len(f.Require) != 1 {
			t.Fatal(line, err)
		}
		d := f.Require[0]
		token := text[d.VersionStart:d.VersionEnd]
		if d.Declared != "v1.2.3" || !(token == "v1.2.3" || token == `"\x761.2.3"`) {
			t.Fatal(line, token, d)
		}
	}
}

func TestInvalidModule(t *testing.T) {
	const valid = "module example.com/demo\nrequire example.com/a v1.2.3\n"
	for _, text := range []string{
		"", "module \"\"", "require a v1.0.0", "\ufeff" + valid, valid + "require (",
		valid + "require \"\" v1.0.0", valid + "require example.com/b latest",
		valid + "require example.com/b/v2 v1.0.0", valid + "exclude missing",
		valid + "replace invalid", valid + "unknown directive", valid + "// \xff",
	} {
		if f, err := Parse(text); err == nil || f != nil {
			t.Errorf("accepted bad text: %q", text)
		}
	}
}

func TestDuplicateDeclarations(t *testing.T) {
	const text = "module demo\nrequire example.com/a v1.2.3\nrequire example.com/a v1.4.5"
	f, err := Parse(text)
	if err != nil || len(f.Require) != 2 {
		t.Fatal(f, err)
	}
	if f.Require[0].VersionEnd >= f.Require[1].VersionStart || f.Require[1].VersionEnd != len(text) {
		t.Fatal(f.Require)
	}
}
