package lsp

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
)

func TestMarkdownHoverTargets(t *testing.T) {
	displayEnv(t, "wave", "false")
	t.Setenv("GOMOD_LSP_CHANGELOG", "false")
	testproxy.Start(t, nil)
	const text = "module example.com/demo\r\n\r\ngo 1.23\r\n\r\nrequire \"example.com/lib\" \"v1.0.0\" // v1.0.0\r\nrequire example.com/other v0.1.0 // indirect\r\n"
	mod := testproxy.Module(t, text, testproxy.Sum+otherSum)
	uri := fileURI(filepath.Join(mod.ModuleRoot, "go.mod"))
	p := startConfigured(t, false, object{"textDocument": object{"hover": object{"contentFormat": []string{"markdown", "plaintext"}}}})
	p.open(uri, text)
	p.diagnostics(uri, 1)
	for _, tc := range []struct{ start, end int }{{8, 25}, {26, 34}} {
		for col := tc.start; col < tc.end; col++ {
			var h struct {
				Contents struct{ Kind, Value string }
				Range    span
			}
			p.call("textDocument/hover", object{"textDocument": object{"uri": uri}, "position": position{Line: 4, Character: col}}, &h)
			want := span{Start: position{Line: 4, Character: tc.start}, End: position{Line: 4, Character: tc.end}}
			if h.Range != want || h.Contents.Kind != "markdown" {
				t.Fatalf("col %d: %+v", col, h)
			}
			for _, part := range []string{"v1.0.0  →  v1.2.0", "次版本更新", "example.com/lib", "已撤回", "\n---\n", "发布于", "检查于"} {
				if !strings.Contains(h.Contents.Value, part) {
					t.Fatal(part, h)
				}
			}
			if strings.Contains(h.Contents.Value, "更新日志") {
				t.Fatal("disabled changelog", h)
			}
		}
	}
	for _, at := range []position{{Line: 4, Character: 0}, {Line: 4, Character: 25}, {Line: 4, Character: 34}, {Line: 4, Character: 39}, {Line: 5, Character: 8}, {Line: 5, Character: 28}} {
		if h := p.hoverAt(uri, at); h != "" {
			t.Fatal(at, h)
		}
	}
	p.stop()
}

func TestPrereleaseSettings(t *testing.T) {
	testproxy.Start(t, nil)
	for _, tc := range []struct{ mode, current, want string }{
		{"", "v1.4.0-beta.14", "v1.4.0-beta.15"},
		{"stable", "v1.4.0-beta.14", ""},
		{"auto", "v1.0.0", "v1.2.0"},
		{"all", "v1.0.0", "v1.4.0-beta.15"},
	} {
		t.Run(tc.mode+"/"+tc.current, func(t *testing.T) {
			displayEnv(t, "both", "false")
			t.Setenv("GOMOD_LSP_PRERELEASE", tc.mode)
			t.Setenv("GOMOD_LSP_CHANGELOG", "false")
			text := strings.ReplaceAll(testproxy.Text, "v1.0.0", tc.current)
			s := testproxy.Module(t, text, strings.ReplaceAll(testproxy.Sum, "v1.0.0", tc.current))
			uri := fileURI(filepath.Join(s.ModuleRoot, "go.mod"))
			p := startConfigured(t, true, object{})
			p.open(uri, text)
			if tc.want != "" {
				if msg := p.diagnostics(uri, 1).Params.Diagnostics[0].Message; !strings.Contains(msg, tc.want) {
					t.Fatal(msg)
				}
			}
			p.refreshed()
			hints := p.hints(uri, span{End: position{Line: 5}})
			hover := p.hoverAt(uri, position{Line: 4, Character: 25})
			if tc.want == "" {
				if len(hints) != 0 || (!strings.Contains(hover, "未发现可用更新") && !strings.Contains(hover, "候选不符合更新策略")) {
					t.Fatal(hints, hover)
				}
			} else {
				if len(hints) != 1 || len(hints[0].TextEdits) != 1 || hints[0].TextEdits[0].NewText != tc.want || !strings.Contains(hover, tc.want) {
					t.Fatal(hints, hover)
				}
				if strings.Contains(tc.want, "beta") && (!strings.Contains(hover, "预发布版") || strings.Contains(hover, "未提供")) {
					t.Fatal(hover)
				}
			}
			p.stop()
		})
	}
}

func TestMinorUpdateKeepsGoWarningsOnly(t *testing.T) {
	d := openDocument{mode: wave, parsed: &modfile.File{Require: []modfile.Dependency{{Path: "golang.org/x/crypto", Declared: "v0.61.0", Indirect: true}}},
		report: update.Report{Results: []update.Result{{State: update.Available, Candidate: "v0.62.0", Kind: "minor", Deprecated: "use another module"}}}}
	card := d.updateCard(0)
	if strings.Contains(card, "可能不兼容") || !strings.Contains(card, "间接依赖") || !strings.Contains(card, "次版本更新") || !strings.Contains(card, "Go 报告模块已废弃") {
		t.Fatal(card)
	}
}

func TestMarkdownNotesAreText(t *testing.T) {
	d := openDocument{mode: wave, parsed: &modfile.File{Require: []modfile.Dependency{{Path: "example.com/my-lib", Declared: "v1.1.0", Indirect: true}}},
		report: update.Report{Results: []update.Result{{Candidate: "v1.1.1", Kind: "patch"}}},
		notes:  map[int]string{0: "- [link](command:run)\n* ![image](https://example.com)\n---"}}
	card := d.updateCard(0)
	if !strings.Contains(card, "补丁版本更新") || !strings.Contains(card, "间接依赖") || strings.Contains(card, "](") || strings.Count(card, "\n---\n") != 2 || !strings.Contains(card, "- \\[link\\]") {
		t.Fatal(card)
	}
}
