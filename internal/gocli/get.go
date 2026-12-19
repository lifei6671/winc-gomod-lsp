package gocli

import (
	"context"
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/mod/module"
)

var ErrUnsafe = errors.New("UPGRADE_PLAN_UNSAFE")

type Plan struct {
	Mod, Sum string
}

// Get runs the solver exclusively on copies. The caller must validate the
// proposed dependency changes and recheck the original inputs before use.
func Get(ctx context.Context, in Input, path, version string) (Plan, error) {
	if !in.Key.HasSum || module.Check(path, version) != nil || module.CanonicalVersion(version) != version || strings.Contains(path, "...") {
		return Plan{}, ErrUnsafe
	}
	if err := ctx.Err(); err != nil {
		return Plan{}, err
	}
	return withFiles(in, func(root *os.Root, modpath string) (Plan, error) {
		_, err := execute(ctx, in, "get", "-modfile="+modpath, path+"@"+version)
		if err != nil {
			return Plan{}, err
		}
		mod, err := regular(root, modCopy)
		if err != nil {
			return Plan{}, ErrFiles
		}
		sum, err := regular(root, sumCopy)
		if err != nil {
			return Plan{}, ErrFiles
		}
		if !utf8.Valid(mod) || !utf8.Valid(sum) || len(mod)+len(sum) > 8<<20 {
			return Plan{}, ErrUnsafe
		}
		return Plan{lineEndings(in.mod, string(mod)), lineEndings(string(in.sum), string(sum))}, nil
	})
}

func lineEndings(original, proposed string) string {
	if strings.Contains(original, "\r\n") {
		return strings.ReplaceAll(strings.ReplaceAll(proposed, "\r\n", "\n"), "\n", "\r\n")
	}
	return proposed
}
