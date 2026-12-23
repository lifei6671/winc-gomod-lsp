package gocli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

type Module struct {
	Path, Version       string
	Time                time.Time
	Main, Indirect      bool
	Replace, Update     *Module
	Retracted, Versions []string
	Deprecated          string
	Error               *struct{ Err string }
}

type Modules map[string]Module

func List(ctx context.Context, in Input, f *modfile.File, indirect bool, allowPrerelease func(string) bool) (mods Modules, err error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if module.CheckImportPath(f.Module) != nil {
		return nil, ErrQuery
	}
	for _, d := range f.Require {
		if module.CheckImportPath(d.Path) != nil {
			return nil, ErrQuery
		}
	}
	return withFiles(in, func(_ *os.Root, modpath string) (Modules, error) {
		return list(ctx, in, f, modpath, indirect, allowPrerelease)
	})
}

const (
	modCopy = "copy.mod"
	sumCopy = "copy.sum"
)

// Only -modfile moves. Go resolves relative replacements from the original
// module root, which remains the command's working directory.
func withFiles[T any](in Input, work func(*os.Root, string) (T, error)) (result T, err error) {
	tmp, e := filepath.EvalSymlinks(os.TempDir())
	if e != nil || !filepath.IsAbs(tmp) {
		return result, ErrFiles
	}
	moduleDir, e := filepath.EvalSymlinks(in.Key.Root)
	if e != nil {
		return result, ErrFiles
	}
	if rel, e := filepath.Rel(moduleDir, tmp); e == nil && filepath.IsLocal(rel) {
		return result, ErrFiles
	}
	dir, e := os.MkdirTemp(tmp, "gomod-lsp-*")
	if e != nil {
		return result, ErrFiles
	}
	// Remove only our own files and empty directory, never an unexpected
	// file added or substituted during the command.
	created, e := os.Lstat(dir)
	if e != nil || !created.IsDir() {
		return result, ErrCleanup
	}
	defer func() {
		current, e := os.Lstat(dir)
		if errors.Is(e, os.ErrNotExist) {
			return
		}
		if e != nil || !os.SameFile(created, current) || os.Remove(dir) != nil {
			err = ErrCleanup
		}
	}()
	root, e := os.OpenRoot(dir)
	if e != nil {
		return result, ErrFiles
	}
	defer root.Close()
	for _, part := range []struct {
		name string
		data []byte
	}{{modCopy, []byte(in.mod)}, {sumCopy, in.sum}} {
		file, e := root.OpenFile(part.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return result, ErrFiles
		}
		info, statErr := file.Stat()
		defer func() {
			current, e := root.Lstat(part.name)
			if errors.Is(e, os.ErrNotExist) {
				return
			}
			if e != nil || info == nil || !os.SameFile(info, current) || root.Remove(part.name) != nil {
				err = ErrCleanup
			}
		}()
		_, e = file.Write(part.data)
		if file.Close() != nil || e != nil || statErr != nil {
			return result, ErrFiles
		}
	}
	return work(root, filepath.Join(dir, modCopy))
}

func list(ctx context.Context, in Input, f *modfile.File, modpath string, indirect bool, allowPrerelease func(string) bool) (Modules, error) {
	// Named -u queries alone can succeed with missing go.sum entries.
	// Resolve the graph first, without requesting updates for every module.
	mods, err := run(ctx, in, modpath, "", []string{"all"})
	if err != nil {
		return nil, err
	}
	if !mods[f.Module].Main {
		return nil, ErrIncomplete
	}
	var paths []string
	preview := make(map[string]string)
	for _, d := range f.Require {
		m, ok := mods[d.Path]
		if (d.Indirect && !indirect) || d.Path == f.Module || d.Path == "go" || d.Path == "toolchain" || f.Replaced(d.Path, d.Canonical) {
			continue
		}
		if !ok || m.Main || m.Version == "" {
			return nil, ErrIncomplete
		}
		if m.Replace == nil && module.Check(d.Path, m.Version) == nil {
			paths = append(paths, d.Path)
			if allowPrerelease != nil && allowPrerelease(d.Canonical) {
				preview[d.Path] = semver.Major(d.Canonical)
			}
		}
	}
	if len(paths) == 0 {
		return mods, nil
	}
	updates, err := run(ctx, in, modpath, "-u", paths)
	if err != nil {
		return nil, err
	}
	// -u can silently omit Update on an offline proxy. It also prefers
	// releases over newer prereleases, so those need the full tag list.
	var verify []string
	for _, path := range paths {
		m := updates[path]
		if m.Version != mods[path].Version {
			return nil, ErrIncomplete
		}
		mods[path] = m
		if (m.Update == nil || preview[path] != "") && m.Replace == nil {
			verify = append(verify, path)
		}
	}
	if len(verify) == 0 {
		return mods, nil
	}
	extra, err := run(ctx, in, modpath, "-versions", verify)
	if err != nil {
		return nil, err
	}
	var queries []string
	chosen := make(map[string]string)
	for _, path := range verify {
		m := mods[path]
		v := extra[path]
		if v.Version != m.Version {
			return nil, ErrIncomplete
		}
		// Untagged modules can have a selected pseudo-version but no
		// listed tags. Leave this module unknown without losing peers.
		if len(v.Versions) == 0 && !module.IsPseudoVersion(m.Version) {
			return nil, ErrIncomplete
		}
		m.Versions = v.Versions
		mods[path] = m
		if major := preview[path]; major != "" {
			if next := newerPrerelease(f, m, major); next != "" {
				queries = append(queries, path+"@"+next)
				chosen[path] = next
			}
		}
	}
	if len(queries) == 0 {
		return mods, nil
	}
	// A list of tags alone doesn't supply publication time or confirm
	// the exact target. Verify all additional candidates in one call.
	targets, err := run(ctx, in, modpath, "-retracted", queries)
	if err != nil {
		return nil, err
	}
	for path, version := range chosen {
		target := targets[path]
		if target.Version != version {
			return nil, ErrIncomplete
		}
		m := mods[path]
		m.Update = &target
		mods[path] = m
	}
	return mods, nil
}

func newerPrerelease(f *modfile.File, m Module, major string) string {
	best := m.Version
	if m.Update != nil && semver.Major(m.Update.Version) == major {
		best = m.Update.Version
	}
	var next string
	for _, v := range m.Versions {
		if semver.Prerelease(v) == "" || semver.Major(v) != major || semver.Compare(v, best) <= 0 ||
			module.IsPseudoVersion(v) || module.Check(m.Path, v) != nil || module.CanonicalVersion(v) != v ||
			f.Excluded(m.Path, v) || f.Replaced(m.Path, v) {
			continue
		}
		next, best = v, v
	}
	return next
}

// Limit diagnostics and module output even when a proxy misbehaves. Continue
// draining both pipes to avoid blocking command shutdown.
type output struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *output) Write(p []byte) (int, error) {
	n := len(p)
	if n > b.limit-b.buf.Len() {
		p = p[:b.limit-b.buf.Len()]
		b.truncated = true
	}
	b.buf.Write(p)
	return n, nil
}

func run(ctx context.Context, in Input, modpath, mode string, paths []string) (Modules, error) {
	args := []string{"list", "-m", "-json", "-mod=readonly", "-modfile=" + modpath}
	if mode != "" {
		args = append(args, mode)
	}
	stdout, err := execute(ctx, in, append(args, paths...)...)
	if err != nil {
		return nil, err
	}
	return decode(stdout)
}

func execute(ctx context.Context, in Input, args ...string) (io.Reader, error) {
	cmd := exec.CommandContext(ctx, in.binary, args...)
	cmd.Dir = in.Key.Root
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
	cmd.WaitDelay = time.Second
	stdout, stderr := &output{limit: 32 << 20}, &output{limit: 32 << 10}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return nil, ErrQuery
		}
		return nil, classify(stderr.buf.String())
	}
	if stdout.truncated {
		return nil, ErrIncomplete
	}
	return &stdout.buf, nil
}

func decode(r io.Reader) (Modules, error) {
	dec := json.NewDecoder(r)
	mods := Modules{}
	for {
		var m Module
		err := dec.Decode(&m)
		if err == io.EOF && len(mods) > 0 {
			return mods, nil
		}
		if err != nil || m.Path == "" {
			return nil, ErrIncomplete
		}
		if _, ok := mods[m.Path]; ok {
			return nil, ErrIncomplete
		}
		if m.Error != nil {
			return nil, classify(m.Error.Err)
		}
		mods[m.Path] = m
	}
}
