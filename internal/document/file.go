package document

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

type File struct {
	URI        string
	ModuleRoot string
	IsSum      bool
	// WorkFile is a workspace candidate, not proof that Go can load it.
	WorkFile string
	WorkErr  error
}

// localPath decodes the URI exactly once. Reject encoded separators, traversal
// and non-local authorities before consulting the filesystem.
func localPath(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" || (u.Host != "" && !strings.EqualFold(u.Host, "localhost")) ||
		u.User != nil || strings.ContainsAny(uri, "?#") || !strings.HasPrefix(u.Path, "/") ||
		strings.HasPrefix(u.Path, "//") || strings.ContainsAny(u.Path, "\\\x00") ||
		!utf8.ValidString(u.Path) || strings.Contains(strings.ToLower(u.EscapedPath()), "%2f") {
		return "", errors.New("invalid local file URI")
	}
	for part := range strings.SplitSeq(u.Path, "/") {
		if part == "." || part == ".." {
			return "", errors.New("relative URI component")
		}
	}
	name := u.Path
	if runtime.GOOS == "windows" {
		name = strings.TrimPrefix(name, "/")
		if len(name) < 3 || name[1:3] != ":/" || !asciiLetter(name[0]) ||
			(len(name) > 3 && !filepath.IsLocal(filepath.FromSlash(name[3:]))) {
			return "", errors.New("expected local drive path")
		}
	}
	return filepath.Clean(filepath.FromSlash(name)), nil
}

func asciiLetter(b byte) bool { return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' }

// Resolve checks existing regular files only on open/save. With no advertised
// workspace the explicitly opened file is the scope, never the process cwd.
func Resolve(uri string, roots []string) (File, error) {
	name, err := localPath(uri)
	if err != nil {
		return File{}, err
	}
	base := filepath.Base(name)
	if (base != "go.mod" && base != "go.sum") || strings.HasSuffix(uri, "/") {
		return File{}, errors.New("expected go.mod or go.sum")
	}
	info, err := moduleInfo(name, roots)
	if err != nil {
		return File{}, err
	}
	if !info.Mode().IsRegular() {
		return File{}, errors.New("not a regular module file")
	}
	dir := filepath.Dir(name)
	work, err := findWork(dir, os.Getenv("GOWORK"))
	return File{URI: uri, ModuleRoot: dir, IsSum: base == "go.sum", WorkFile: work, WorkErr: err}, nil
}

func moduleInfo(name string, roots []string) (os.FileInfo, error) {
	if len(roots) == 0 {
		return os.Lstat(name)
	}
	for _, uri := range roots {
		root, err := localPath(uri)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(root, name)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		// EvalSymlinks alone can miss Windows junctions. Resolve each
		// component under the root handle and reject a linked go.mod.
		scope, err := os.OpenRoot(root)
		if err != nil {
			continue
		}
		info, err := scope.Lstat(rel)
		scope.Close()
		if err == nil {
			return info, nil
		}
	}
	return nil, errors.New("module file inaccessible within workspace")
}

func findWork(dir, setting string) (string, error) {
	switch setting {
	case "off":
		return "", nil
	case "", "auto":
		for {
			name := filepath.Join(dir, "go.work")
			info, err := os.Stat(name)
			if err == nil && !info.IsDir() {
				return name, nil
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
			parent := filepath.Dir(dir)
			if parent == dir || parent == runtime.GOROOT() {
				return "", nil
			}
			dir = parent
		}
	default:
		if !filepath.IsAbs(setting) {
			return "", errors.New("GOWORK must be absolute")
		}
		// This is user configuration. Defer loading the file to the Go CLI.
		return filepath.Clean(setting), nil
	}
}
