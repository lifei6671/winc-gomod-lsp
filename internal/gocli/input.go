// Package gocli inspects saved modules with the user's Go toolchain.
package gocli

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
)

// Errors passed to the server never include CLI output, paths or credentials.
var (
	ErrNotFound   = errors.New("GO_NOT_FOUND")
	ErrTooOld     = errors.New("GO_TOO_OLD")
	ErrDirty      = errors.New("DIRTY_DOCUMENT")
	ErrFiles      = errors.New("MODULE_FILES")
	ErrSum        = errors.New("SUM_REQUIRED")
	ErrQuery      = errors.New("QUERY_FAILED")
	ErrProxy      = errors.New("PROXY_ERROR")
	ErrAuth       = errors.New("PRIVATE_AUTH")
	ErrIncomplete = errors.New("INCOMPLETE_RESULT")
	ErrCleanup    = errors.New("CLEANUP_FAILED")
)

type Key struct {
	Root                  string
	Mod, Sum, Environment [32]byte
	HasSum                bool
}

type Input struct {
	Key    Key
	binary string
	mod    string
	sum    []byte
}

// SumText is the same saved go.sum used for the isolated solver run.
func (in Input) SumText() string { return string(in.sum) }

func Prepare(s document.Snapshot) (Input, error) {
	dir := s.ModuleRoot
	if !filepath.IsAbs(dir) {
		return Input{}, ErrFiles
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Input{}, ErrFiles
	}
	defer root.Close()
	mod, err := regular(root, "go.mod")
	if err != nil {
		return Input{}, ErrFiles
	}
	if sha256.Sum256(mod) != s.Digest {
		return Input{}, ErrDirty
	}
	sum, err := regular(root, "go.sum")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Input{}, ErrFiles
	}
	key := Key{Root: filepath.Clean(dir), Mod: s.Digest, HasSum: err == nil, Sum: sha256.Sum256(sum)}
	binary, err := exec.LookPath("go")
	if err != nil || !filepath.IsAbs(binary) {
		return Input{}, ErrNotFound
	}
	info, err := os.Stat(binary)
	if err != nil || !info.Mode().IsRegular() {
		return Input{}, ErrNotFound
	}
	// Hash the inherited environment and Go's per-user settings, never log them.
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%d\x00%d\x00", binary, info.Size(), info.ModTime().UnixNano())
	env := os.Environ()
	slices.Sort(env)
	for _, v := range env {
		h.Write([]byte(v))
		h.Write([]byte{0})
	}
	settings := os.Getenv("GOENV")
	if settings == "" {
		if cfg, e := os.UserConfigDir(); e == nil {
			settings = filepath.Join(cfg, "go", "env")
		}
	}
	if settings != "" && settings != "off" {
		if !filepath.IsAbs(settings) {
			return Input{}, ErrFiles
		}
		data, e := os.ReadFile(settings)
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return Input{}, ErrFiles
		}
		h.Write(data)
	}
	copy(key.Environment[:], h.Sum(nil))
	return Input{Key: key, binary: binary, mod: s.Text(), sum: sum}, nil
}

func regular(root *os.Root, name string) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrFiles
	}
	return root.ReadFile(name)
}

func classify(stderr string) error {
	switch {
	case strings.Contains(stderr, "requires go >="), strings.Contains(stderr, "maximum version supported"), strings.Contains(stderr, "unknown directive: toolchain"):
		return ErrTooOld
	case strings.Contains(stderr, "missing go.sum entry"), strings.Contains(stderr, "updates to go.sum needed"):
		return ErrSum
	case strings.Contains(stderr, "401 Unauthorized"), strings.Contains(stderr, "403 Forbidden"), strings.Contains(stderr, "authentication failed"), strings.Contains(stderr, "terminal prompts disabled"):
		return ErrAuth
	case strings.Contains(stderr, "checksum mismatch"), strings.Contains(stderr, "invalid version:"):
		return ErrQuery
	case strings.Contains(stderr, "GOPROXY"), strings.Contains(stderr, "https://"), strings.Contains(stderr, "http://"),
		strings.Contains(stderr, "file://"), strings.Contains(stderr, "dial tcp"), strings.Contains(stderr, "i/o timeout"):
		return ErrProxy
	default:
		return ErrQuery
	}
}
