package document

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func uriFor(name string) string {
	path := filepath.ToSlash(name)
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func makeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLocalModules(t *testing.T) {
	t.Setenv("GOWORK", "off")
	root := t.TempDir()
	name := filepath.Join(root, "含 空格+#%2F", "go.mod")
	makeFile(t, name)
	uri := uriFor(name)
	roots := []string{uriFor(t.TempDir()), uriFor(root)}
	for _, input := range []string{uri, strings.Replace(uri, "file:///", "file://localhost/", 1)} {
		file, err := Resolve(input, roots)
		if err != nil || file.URI != input || file.ModuleRoot != filepath.Dir(name) {
			t.Fatal(input, file, err)
		}
	}
	if runtime.GOOS == "windows" {
		escaped := strings.Replace(uri[8:], ":", "%3A", 1)
		if _, err := Resolve("file:///"+escaped, nil); err != nil {
			t.Fatal(err)
		}
	}
	wrong := filepath.Join(root, "other.mod")
	makeFile(t, wrong)
	sum := filepath.Join(filepath.Dir(name), "go.sum")
	makeFile(t, sum)
	if file, err := Resolve(uriFor(sum), roots); err != nil || !file.IsSum || file.ModuleRoot != filepath.Dir(name) {
		t.Fatal(file, err)
	}
	otherSum := filepath.Join(root, "other.sum")
	makeFile(t, otherSum)
	if _, err := Resolve(uriFor(otherSum), roots); err == nil {
		t.Fatal("accepted other.sum")
	}
	dir := filepath.Join(root, "go.mod")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		uriFor(dir), uriFor(wrong), uriFor(filepath.Join(root, "missing", "go.mod")), uri + "/", uri + "?", uri + "#x", uri + "?key=1",
		"untitled:go.mod", "file:go.mod", "file://user@localhost/share/go.mod", "file://remote/share/go.mod", "file:////host/share/go.mod",
		strings.Replace(uri, "/go.mod", "%2Fgo.mod", 1), strings.Replace(uri, "/go.mod", "/%2e%2e/go.mod", 1),
		"file:///%00/go.mod", "file:///bad%zz/go.mod", "file:///bad%5Cgo.mod", "file:///%ff/go.mod",
	} {
		if _, err := Resolve(input, nil); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	if _, err := Resolve(uri, roots[:1]); err == nil {
		t.Fatal("outside workspace")
	}
	if _, err := Resolve(uri, []string{"https://invalid"}); err == nil {
		t.Fatal("invalid root authorizes local access")
	}
}

func TestSymlinkOutsideWorkspace(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	makeFile(t, filepath.Join(outside, "go.mod"))
	link := filepath.Join(root, "nested")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := Resolve(uriFor(filepath.Join(link, "go.mod")), []string{uriFor(root)}); err == nil {
		t.Fatal("followed link outside root")
	}
}

func TestJunctionOutsideWorkspace(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows junction")
	}
	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	makeFile(t, filepath.Join(base, "outside", "go.mod"))
	// Use only constant arguments. Junctions do not need symlink privileges.
	cmd := exec.CommandContext(t.Context(), "cmd.exe", "/d", "/c", "mklink", "/J", `workspace\link`, "outside")
	cmd.Dir = base
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
	name := filepath.Join(root, "link", "go.mod")
	if _, err := os.Stat(name); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(uriFor(name), []string{uriFor(root)}); err == nil {
		t.Fatal("followed junction outside root")
	}
}

func TestWorkspaceDiscovery(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nested", "module")
	mod := filepath.Join(dir, "go.mod")
	makeFile(t, mod)
	work := filepath.Join(root, "go.work")
	makeFile(t, work)
	check := func(env, want string, invalid bool) {
		t.Helper()
		t.Setenv("GOWORK", env)
		f, err := Resolve(uriFor(mod), []string{uriFor(dir)})
		if err != nil || f.WorkFile != want || (f.WorkErr != nil) != invalid {
			t.Fatalf("GOWORK=%q: %+v, %v", env, f, err)
		}
	}
	check("", work, false)
	near := filepath.Join(dir, "go.work")
	makeFile(t, near)
	check("auto", near, false)
	check("off", "", false)
	check(work, work, false)
	check("relative.work", "", true)
}
