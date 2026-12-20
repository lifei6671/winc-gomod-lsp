// Package modfile locates Go dependency declarations in the original editor text.
package modfile

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	xmod "golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

type File struct {
	Module      string
	ModuleStart int // byte offset of the module keyword, after any leading comments
	Go          string
	Toolchain   string
	Require     []Dependency
	Replace     []Replacement
	Exclude     []module.Version
}

type Replacement struct {
	Old, New module.Version
}

type Dependency struct {
	Path                     string
	Declared                 string // unquoted spelling before Go canonicalization
	Canonical                string
	Indirect                 bool
	PathStart, PathEnd       int
	VersionStart, VersionEnd int // original UTF-8 bytes, including quotes, end exclusive
}

func (f *File) Replaced(path, version string) bool {
	for _, r := range f.Replace {
		if r.Old.Path == path && (r.Old.Version == "" || r.Old.Version == version) {
			return true
		}
	}
	return false
}

func (f *File) Excluded(path, version string) bool {
	for _, v := range f.Exclude {
		if v.Path == path && v.Version == version {
			return true
		}
	}
	return false
}

// Parse returns no partial result on malformed or ambiguous input. All offsets
// refer to text, not a reformatted file or the normalized x/mod tokens.
func Parse(text string) (*File, error) {
	if !utf8.ValidString(text) {
		return nil, errors.New("invalid UTF-8 in go.mod")
	}
	f, err := xmod.Parse("go.mod", []byte(text), nil)
	if err != nil {
		return nil, err
	}
	if f.Module == nil || f.Module.Mod.Path == "" {
		return nil, errors.New("missing module path")
	}
	start, _ := f.Module.Syntax.Span()
	if f.Module.Syntax.InBlock {
		// In a module (...) block the inner line starts at the module path.
		for _, stmt := range f.Syntax.Stmt {
			if block, ok := stmt.(*xmod.LineBlock); ok && len(block.Line) == 1 && block.Line[0] == f.Module.Syntax {
				start = block.Start
				break
			}
		}
	}
	out := &File{Module: f.Module.Mod.Path, ModuleStart: start.Byte, Require: make([]Dependency, 0, len(f.Require))}
	if f.Go != nil {
		out.Go = f.Go.Version
	}
	if f.Toolchain != nil {
		out.Toolchain = f.Toolchain.Name
	}
	for _, r := range f.Replace {
		out.Replace = append(out.Replace, Replacement{Old: r.Old, New: r.New})
	}
	for _, e := range f.Exclude {
		out.Exclude = append(out.Exclude, e.Mod)
	}
	for _, r := range f.Require {
		d, err := dependency(text, r)
		if err != nil {
			return nil, fmt.Errorf("go.mod:%d: %w", r.Syntax.Start.Line, err)
		}
		out.Require = append(out.Require, d)
	}
	return out, nil
}

func dependency(text string, req *xmod.Require) (Dependency, error) {
	line := req.Syntax
	from, to := line.Span()
	raw := text[from.Byte:to.Byte]
	tokens := line.Token
	if !line.InBlock {
		if len(tokens) != 3 || tokens[0] != "require" {
			return Dependency{}, errors.New("invalid require directive")
		}
		raw = strings.TrimLeft(raw[len("require"):], " \t\r")
		tokens = tokens[1:]
	}
	if len(tokens) != 2 || req.Mod.Path == "" || tokens[1] != req.Mod.Version {
		return Dependency{}, errors.New("invalid requirement")
	}
	// A quoted path can contain escapes and may directly precede the version.
	// x/mod rewrites both tokens, so locate the end of the original path first.
	path, err := FieldPrefix(raw)
	if err != nil {
		return Dependency{}, err
	}
	token := strings.TrimLeft(raw[len(path):], " \t\r")
	version := token
	if strings.HasPrefix(token, "\"") {
		var err error
		version, err = strconv.Unquote(token)
		if err != nil {
			return Dependency{}, err
		}
	}
	if version == "" || module.CanonicalVersion(version) != req.Mod.Version {
		return Dependency{}, errors.New("version token does not match parsed version")
	}
	return Dependency{Path: req.Mod.Path, Declared: version, Canonical: req.Mod.Version, Indirect: req.Indirect,
		PathStart: to.Byte - len(raw), PathEnd: to.Byte - len(raw) + len(path),
		VersionStart: to.Byte - len(token), VersionEnd: to.Byte}, nil
}

// FieldPrefix returns the original spelling of a non-punctuation field at
// the start of a line fragment. x/mod normalizes paths and versions in place.
func FieldPrefix(s string) (string, error) {
	if strings.HasPrefix(s, "\"") || strings.HasPrefix(s, "`") {
		return strconv.QuotedPrefix(s)
	}
	if i := strings.IndexAny(s, " \t\r\n()[]{},"); i >= 0 {
		s = s[:i]
	}
	field, _, _ := strings.Cut(s, "//")
	return field, nil
}
