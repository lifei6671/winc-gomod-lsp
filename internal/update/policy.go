// Package update matches Go's selected modules to declarations and shares
// read-only checks across open documents.
package update

import (
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

type State string

const (
	Unknown   State = "Unknown"
	Available State = "UpdateAvailable"
	Current   State = "Up-to-date"
	Replaced  State = "Replaced"
	Excluded  State = "Excluded"
	Filtered  State = "Filtered"
)

type Result struct {
	Path, Declared, Selected, Candidate string
	State                               State
	Kind                                string
	Published                           time.Time
	Retracted                           []string
	Deprecated                          string
}

// Results are in declaration order. Never put offsets or document generations
// in the cache: even matching declarations can be at different positions.
func evaluate(f *modfile.File, mods gocli.Modules, indirect bool) []Result {
	results := make([]Result, len(f.Require))
	for i, d := range f.Require {
		results[i] = candidate(f, d, mods[d.Path], indirect)
	}
	return results
}

func candidate(f *modfile.File, d modfile.Dependency, m gocli.Module, indirect bool) Result {
	r := Result{Path: d.Path, Declared: d.Declared, State: Unknown}
	switch {
	case (d.Indirect && !indirect) || d.Path == "go" || d.Path == "toolchain" || d.Path == f.Module || m.Main:
		r.State = Filtered
		return r
	case f.Replaced(d.Path, d.Canonical) || m.Replace != nil || f.Replaced(d.Path, m.Version):
		r.State = Replaced
		return r
	case f.Excluded(d.Path, d.Canonical):
		r.State = Excluded
		return r
	case m.Path != d.Path || m.Error != nil || module.Check(d.Path, m.Version) != nil || semver.Compare(m.Version, d.Canonical) < 0:
		return r
	}
	r.Selected, r.Retracted, r.Deprecated = m.Version, m.Retracted, m.Deprecated
	u := m.Update
	if u == nil {
		if len(m.Versions) > 0 {
			for _, v := range m.Versions {
				if !semver.IsValid(v) || semver.Compare(v, m.Version) > 0 && semver.Prerelease(v) == "" {
					return r
				}
			}
			r.State = Current
		}
		return r
	}
	v := u.Version
	switch {
	case u.Error != nil || u.Path != d.Path || module.Check(d.Path, v) != nil || module.CanonicalVersion(v) != v || semver.Compare(v, m.Version) <= 0:
		return r
	case f.Excluded(d.Path, v):
		r.State = Excluded
	case f.Replaced(d.Path, v) || u.Replace != nil:
		r.State = Replaced
	case len(u.Retracted) > 0 || module.IsPseudoVersion(v) || semver.Prerelease(v) != "" || semver.Major(v) != semver.Major(d.Canonical):
		r.State = Filtered
	default:
		r.State, r.Candidate, r.Kind = Available, v, "patch"
		r.Published = u.Time
		if semver.MajorMinor(v) != semver.MajorMinor(d.Canonical) {
			r.Kind = "minor"
		}
	}
	return r
}
