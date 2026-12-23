package gocli

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
	"golang.org/x/mod/module"
)

func query(t *testing.T, ctx context.Context, s document.Snapshot) (Modules, error) {
	t.Helper()
	f, err := modfile.Parse(s.Text())
	if err != nil {
		t.Fatal(err)
	}
	in, err := Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	mods, err := List(ctx, in, f, false, nil)
	after, e := Prepare(s)
	if e != nil || after.Key != in.Key {
		t.Fatal("module files changed", e)
	}
	entries, e := os.ReadDir(s.ModuleRoot)
	if e != nil {
		t.Fatal(e)
	}
	for _, file := range entries {
		if strings.HasPrefix(file.Name(), ".gomod-lsp-") {
			t.Fatal("leaked", file.Name())
		}
	}
	return mods, err
}

func TestRealGo(t *testing.T) {
	testproxy.Start(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/example.com/demo/") {
				t.Error("queried main module")
			}
			next.ServeHTTP(w, r)
		})
	})
	src := testproxy.Text + "\nrequire example.com/local v1.0.0\nreplace example.com/local => \"./local dep\"\n"
	s := testproxy.Module(t, src, testproxy.Sum)
	testproxy.Write(t, s.ModuleRoot, "local dep/go.mod", "module example.com/local\n\ngo 1.23\n")
	testproxy.Write(t, s.ModuleRoot, "go.work", "invalid workspace")
	testproxy.Write(t, s.ModuleRoot, "vendor/modules.txt", "inconsistent")
	t.Setenv("GOWORK", filepath.Join(s.ModuleRoot, "go.work"))
	t.Setenv("GOFLAGS", "-mod=vendor")
	mods, err := query(t, t.Context(), s)
	m := mods["example.com/lib"]
	if err != nil || !mods["example.com/demo"].Main || m.Update == nil || m.Update.Version != "v1.2.0" || len(m.Retracted) != 1 || mods["example.com/local"].Replace == nil {
		t.Fatalf("%+v %v", mods, err)
	}
	t.Logf("Go selected %s -> %s, retracted=%v, unchanged SHA256 mod=%x sum=%x", m.Version, m.Update.Version, m.Retracted, s.Digest, sha256.Sum256([]byte(testproxy.Sum)))
	latest := testproxy.Module(t, strings.ReplaceAll(testproxy.Text, "v1.0.0", "v1.2.0"), strings.ReplaceAll(testproxy.Sum, "v1.0.0", "v1.2.0"))
	mods, err = query(t, t.Context(), latest)
	if err != nil || mods[m.Path].Update != nil || len(mods[m.Path].Versions) == 0 {
		t.Fatal(mods, err)
	}
	t.Setenv("GOPROXY", "off")
	if _, err = query(t, t.Context(), latest); err == nil {
		t.Fatal("cached module with offline proxy looked current")
	}
}

func TestNewerPrerelease(t *testing.T) {
	const path = "example.com/lib"
	m := Module{Path: path, Version: "v1.0.0", Update: &Module{Version: "v1.1.0"},
		Versions: []string{"v1.1.0-rc.1", "v1.2.0-beta.10", "v1.2.0-beta.9", "v1.2.0-rc.1", "v1.3.0-alpha", "v2.0.0-beta.1+incompatible", "v1.5.1-0.20240302123456-0123456789ab"}}
	f := &modfile.File{
		Exclude: []module.Version{{Path: path, Version: "v1.3.0-alpha"}},
		Replace: []modfile.Replacement{{Old: module.Version{Path: path, Version: "v1.2.0-rc.1"}}},
	}
	if got := newerPrerelease(f, m, "v1"); got != "v1.2.0-beta.10" {
		t.Fatal(got)
	}
	m.Update.Version = "v1.2.0"
	if got := newerPrerelease(f, m, "v1"); got != "" {
		t.Fatal(got)
	}
}

func TestRealFailures(t *testing.T) {
	testproxy.Start(t, nil)
	for _, tc := range []struct {
		src  string
		want error
	}{
		{testproxy.Text, ErrSum},
		{strings.Replace(testproxy.Text, "go 1.23", "go 1.999.0", 1), ErrTooOld},
	} {
		s := testproxy.Module(t, tc.src, "")
		if _, err := query(t, t.Context(), s); !errors.Is(err, tc.want) {
			t.Fatal(err, tc.want)
		}
	}
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	testproxy.Write(t, s.ModuleRoot, "go.mod", testproxy.Text+"// concurrent")
	if _, err := Prepare(s); err != ErrDirty {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := Prepare(testproxy.Module(t, testproxy.Text, "")); err != ErrNotFound {
		t.Fatal(err)
	}
}

func TestNoSumLocalReplacement(t *testing.T) {
	testproxy.Start(t, nil)
	src := "module demo\n\ngo 1.23\n\nrequire local v0.0.0\nreplace local => ./dep\n"
	s := testproxy.Module(t, src, "")
	testproxy.Write(t, s.ModuleRoot, "dep/go.mod", "module local\n\ngo 1.23\n")
	mods, err := query(t, t.Context(), s)
	if err != nil || mods["local"].Replace == nil {
		t.Fatal(mods, err)
	}
	if err := os.Mkdir(filepath.Join(s.ModuleRoot, "go.sum"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(s); err != ErrFiles {
		t.Fatal("non-regular go.sum", err)
	}
}

func TestRealTimeout(t *testing.T) {
	started := make(chan struct{}, 1)
	testproxy.Start(t, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-r.Context().Done()
		})
	})
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if _, err := query(t, ctx, s); !errors.Is(err, context.DeadlineExceeded) || len(started) == 0 {
		t.Fatal("expected live timeout", err)
	}
}

func setTemp(t *testing.T, path string) {
	t.Helper()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, path)
	}
}

func TestCopiesOutsideModule(t *testing.T) {
	started := make(chan struct{}, 1)
	testproxy.Start(t, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-r.Context().Done()
		})
	})
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	tmp := filepath.Join(t.TempDir(), "临时 副本")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatal(err)
	}
	setTemp(t, tmp)
	in, err := Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	f, err := modfile.Parse(s.Text())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := List(ctx, in, f, false, nil)
		done <- err
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatal("no live query", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if files, err := os.ReadDir(s.ModuleRoot); err != nil || len(files) != 2 {
		t.Errorf("files during check: %v %v", files, err)
	}
	dirs, err := filepath.Glob(filepath.Join(tmp, "gomod-lsp-*"))
	if err != nil || len(dirs) != 1 {
		t.Errorf("temporary directory: %v %v", dirs, err)
	} else {
		for name, want := range map[string]string{"copy.mod": testproxy.Text, "copy.sum": testproxy.Sum} {
			if data, err := os.ReadFile(filepath.Join(dirs[0], name)); err != nil || string(data) != want {
				t.Errorf("bad copy %s: %v", name, err)
			}
		}
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if dirs, err := filepath.Glob(filepath.Join(tmp, "gomod-lsp-*")); err != nil || len(dirs) != 0 {
		t.Fatal("leaked after cancel", dirs, err)
	}
}

func TestNoModuleFallback(t *testing.T) {
	testproxy.Start(t, nil)
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	child := filepath.Join(s.ModuleRoot, "tmp")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	for _, tmp := range []string{s.ModuleRoot, child, filepath.Join(t.TempDir(), "missing")} {
		setTemp(t, tmp)
		if _, err := query(t, t.Context(), s); !errors.Is(err, ErrFiles) {
			t.Fatalf("unexpected result for %s: %v", tmp, err)
		}
	}
}

func TestTempCleanup(t *testing.T) {
	testproxy.Start(t, nil)
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	tmp := t.TempDir()
	setTemp(t, tmp)
	in, err := Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Get(t.Context(), in, "example.com/lib", "v1.9.0"); err == nil {
		t.Fatal("missing version accepted")
	}
	if _, err := Get(t.Context(), in, "example.com/lib", "v1.2.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := Changelog(t.Context(), in, "example.com/lib", "v1.2.0"); err != nil {
		t.Fatal(err)
	}
	if dirs, err := filepath.Glob(filepath.Join(tmp, "gomod-lsp-*")); err != nil || len(dirs) != 0 {
		t.Fatal("leaked after CLI exit", dirs, err)
	}
	var replaced string
	_, err = withFiles(in, func(root *os.Root, modpath string) (int, error) {
		// Keep the original inode alive so it cannot be reused.
		replaced = modpath
		if err := root.Rename(modCopy, "original"); err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(modCopy, []byte("external"), 0600); err != nil {
			t.Fatal(err)
		}
		return 0, nil
	})
	if !errors.Is(err, ErrCleanup) {
		t.Fatal("unreported substitution", err)
	}
	if data, err := os.ReadFile(replaced); err != nil || string(data) != "external" {
		t.Fatal("foreign file removed", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(replaced), sumCopy)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("owned sum not removed", err)
	}
}

func TestDecode(t *testing.T) {
	for _, v := range []string{"", "[]", "null", `{"Path":"a"} {`, `{"Path":"a"}{"Path":"a"}`, `{"Path":"a"}{"Path":"b","Error":{"Err":"private-secret"}}`} {
		if mods, err := decode(strings.NewReader(v)); mods != nil || err == nil || strings.Contains(err.Error(), "private-secret") {
			t.Fatal(mods, err)
		}
	}
	out := &output{limit: 8}
	out.Write([]byte("123456789"))
	if !out.truncated || out.buf.Len() != 8 {
		t.Fatal(out)
	}
}
