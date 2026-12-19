package update

import (
	"context"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
)

// Notes shares the process limit and requires the same saved inputs as the check.
func (c *Checker) Notes(ctx context.Context, s document.Snapshot, key gocli.Key, r Result) (string, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	in, err := gocli.Prepare(s)
	if err != nil || in.Key != key || r.State != Available {
		return "", gocli.ErrDirty
	}
	note, err := gocli.Changelog(ctx, in, r.Path, r.Candidate)
	if err != nil {
		return "", err
	}
	current, err := gocli.Prepare(s)
	if err != nil || current.Key != key {
		return "", gocli.ErrDirty
	}
	return note, nil
}
