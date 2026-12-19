package update

import (
	"context"
	"slices"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"golang.org/x/mod/semver"
)

// Plan shares the checker's process budget. Explicit upgrades never retry.
func (c *Checker) Plan(ctx context.Context, in gocli.Input, before *modfile.File, r Result) (gocli.Plan, error) {
	if r.State != Available || semver.Compare(r.Candidate, r.Selected) <= 0 {
		return gocli.Plan{}, gocli.ErrUnsafe
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return gocli.Plan{}, ctx.Err()
	}
	plan, err := gocli.Get(ctx, in, r.Path, r.Candidate)
	if err != nil {
		return gocli.Plan{}, err
	}
	after, err := modfile.Parse(plan.Mod)
	if err != nil || !safeChange(before, after, r) {
		return gocli.Plan{}, gocli.ErrUnsafe
	}
	return plan, nil
}

// Permit solver changes to indirect dependencies, but no downgrade or
// promotion of an unrelated dependency to a direct requirement.
func safeChange(before, after *modfile.File, r Result) bool {
	if before.Module != after.Module || before.Go != after.Go || before.Toolchain != after.Toolchain ||
		!slices.Equal(before.Replace, after.Replace) || !slices.Equal(before.Exclude, after.Exclude) {
		return false
	}
	old := make(map[string]modfile.Dependency, len(before.Require))
	for _, d := range before.Require {
		if _, dup := old[d.Path]; dup {
			return false
		}
		old[d.Path] = d
	}
	found := false
	seen := make(map[string]bool, len(after.Require))
	for _, d := range after.Require {
		if seen[d.Path] {
			return false
		}
		seen[d.Path] = true
		prev, ok := old[d.Path]
		if ok && semver.Compare(d.Canonical, prev.Canonical) < 0 {
			return false
		}
		switch {
		case d.Path == r.Path:
			if !ok || prev.Indirect || d.Indirect || prev.Declared != r.Declared || d.Canonical != r.Candidate || semver.Compare(d.Canonical, prev.Canonical) <= 0 {
				return false
			}
			found = true
		case !d.Indirect:
			if !ok || prev.Indirect || d.Canonical != prev.Canonical {
				return false
			}
		case ok && !prev.Indirect:
			return false
		}
	}
	for _, d := range before.Require {
		if !d.Indirect && !seen[d.Path] {
			return false
		}
	}
	return found
}
