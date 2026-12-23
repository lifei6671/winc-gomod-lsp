package update

import (
	"testing"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"golang.org/x/mod/module"
)

func TestPolicy(t *testing.T) {
	const path = "example.com/lib"
	for _, tc := range []struct {
		declared, selected, next string
		want                     State
	}{
		{"v1.0.0", "v1.9.0", "v1.10.0", Available},
		{"v1.0.0", "v1.9.0", "v1.8.1", Unknown},
		{"v1.0.0", "v1.0.0", "v1.1.0-rc.1", Filtered},
		{"v1.0.0", "v1.0.0", "v1.0.1-0.20240302123456-0123456789ab", Filtered},
		{"v1.0.0", "v1.0.0", "v2.0.0+incompatible", Filtered},
		{"v2.0.0+incompatible", "v2.0.0+incompatible", "v2.1.0+incompatible", Available},
		{"v0.0.0-20240302123456-0123456789ab", "v0.0.0-20240302123456-0123456789ab", "v0.1.0", Available},
		{"v1.0.0", "v1.0.0", "bad", Unknown},
	} {
		d := modfile.Dependency{Path: path, Declared: tc.declared, Canonical: tc.declared}
		m := gocli.Module{Path: path, Version: tc.selected, Update: &gocli.Module{Path: path, Version: tc.next}, Retracted: []string{"old"}, Deprecated: "moved"}
		r := candidate(&modfile.File{}, d, m, Policy{})
		if r.State != tc.want || r.Selected != tc.selected || r.Deprecated != "moved" || len(r.Retracted) != 1 || (r.Candidate != "") != (tc.want == Available) {
			t.Error(tc, r)
		}
	}
	d := modfile.Dependency{Path: path, Declared: "v1.0.0", Canonical: "v1.0.0"}
	f := &modfile.File{}
	m := gocli.Module{Path: path, Version: d.Canonical}
	check := func(want State) {
		t.Helper()
		if r := candidate(f, d, m, Policy{}); r.State != want || r.Candidate != "" {
			t.Fatal(want, r)
		}
	}
	check(Unknown)
	m.Versions = []string{"v1.0.0"}
	check(Current)
	m.Update = &gocli.Module{Path: path + "/v2", Version: "v2.1.0"}
	check(Unknown)
	m.Update = &gocli.Module{Path: path, Version: "v1.0.1", Retracted: []string{"bad"}}
	check(Filtered)
	m.Update.Retracted = nil
	f.Exclude = []module.Version{{Path: path, Version: "v1.0.1"}}
	check(Excluded)
	f.Replace = []modfile.Replacement{{Old: module.Version{Path: path}}}
	check(Replaced)
	d.Indirect = true
	check(Filtered)
}

func TestPrereleasePolicy(t *testing.T) {
	const path = "example.com/lib"
	const beta = "v1.0.0-beta.14"
	const pseudo = "v1.0.1-0.20240302123456-0123456789ab"
	for _, tc := range []struct {
		mode, current, next string
		state               State
		kind                string
	}{
		{"", beta, "v1.0.0-beta.15", Available, "prerelease"},
		{"auto", "v1.0.0-beta.9", beta, Available, "prerelease"},
		{"auto", beta, "v1.0.0-rc.1", Available, "prerelease"},
		{"auto", beta, "v1.0.0", Available, "release"},
		{"stable", beta, "v1.0.0-rc.1", Filtered, ""},
		{"stable", beta, "v1.0.0", Available, "release"},
		{"auto", "v1.0.0", "v1.1.0-beta.1", Filtered, ""},
		{"invalid", "v1.0.0", "v1.1.0-beta.1", Filtered, ""},
		{"all", "v1.0.0", "v1.1.0-beta.1", Available, "prerelease"},
		{"auto", pseudo, "v1.1.0-beta.1", Filtered, ""},
		{"all", beta, pseudo, Filtered, ""},
		{"all", beta, "v2.0.0-rc.1+incompatible", Filtered, ""},
		{"all", beta, "v1.0.0-beta.9", Unknown, ""},
	} {
		d := modfile.Dependency{Path: path, Declared: tc.current, Canonical: tc.current}
		m := gocli.Module{Path: path, Version: tc.current, Update: &gocli.Module{Path: path, Version: tc.next}}
		p := Policy{Prerelease: tc.mode}
		got := candidate(&modfile.File{}, d, m, p)
		if got.State != tc.state || got.Kind != tc.kind || (got.Candidate != "") != (tc.state == Available) {
			t.Error(tc, got)
		}
		if tc.state == Available {
			m.Update.Retracted = []string{"withdrawn"}
			if got := candidate(&modfile.File{}, d, m, p); got.State != Filtered || got.Candidate != "" {
				t.Error(tc, got)
			}
		}
	}
}
