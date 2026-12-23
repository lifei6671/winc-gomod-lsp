package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

var upgradeResult = Result{State: Available, Path: "example.com/lib", Declared: "v1.0.0", Selected: "v1.0.0", Candidate: "v1.2.0"}

func TestValidatePlan(t *testing.T) {
	src := testproxy.Text + "require example.com/other v0.2.0\nrequire example.com/ind v1.1.0 // indirect\n"
	proposed := strings.Replace(src, "v1.0.0", "v1.2.0", 1)
	parse := func(text string) *modfile.File {
		f, err := modfile.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	before := parse(src)
	for _, tc := range []struct {
		from, to string
		ok       bool
	}{
		{"v1.1.0", "v1.3.0", true}, {"v1.1.0", "v1.0.0", false}, {"v1.2.0", "v1.0.0", false},
		{"v1.2.0", "v1.2.1", false}, {"v1.2.0", "v1.2.0 // indirect", false},
		{"v0.2.0", "v0.3.0", false}, {"require example.com/other v0.2.0", "", false},
		{"go 1.23", "go 1.24", false}, {"go 1.23", "go 1.23\ntoolchain go1.24.0", false},
		{"example.com/demo", "example.com/bad", false}, {" // indirect", "", false},
		{"go 1.23", "go 1.23\nreplace example.com/lib => ../lib", false},
		{"go 1.23", "go 1.23\nrequire example.com/new v1.2.0 // indirect", true},
		{"go 1.23", "go 1.23\nrequire example.com/new v1.2.0", false},
		{"go 1.23", "go 1.23\nrequire example.com/lib v1.2.0", false},
	} {
		if got := safeChange(before, parse(strings.Replace(proposed, tc.from, tc.to, 1)), upgradeResult); got != tc.ok {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}

func TestPrereleasePlan(t *testing.T) {
	testproxy.Start(t, nil)
	const old, next = "v1.4.0-beta.14", "v1.4.0-beta.15"
	src := strings.ReplaceAll(testproxy.Text, "v1.0.0", old)
	s := testproxy.Module(t, src, strings.ReplaceAll(testproxy.Sum, "v1.0.0", old))
	f, err := modfile.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	in, err := gocli.Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	c := New(Policy{})
	defer c.Wait()
	r := c.Check(t.Context(), s, f, false)
	if r.Err != nil || len(r.Results) != 1 || r.Results[0].Candidate != next {
		t.Fatal(r)
	}
	plan, err := c.Plan(t.Context(), in, f, r.Results[0])
	if err != nil || !strings.Contains(plan.Mod, next) || !strings.Contains(plan.Sum, next+" h1:") {
		t.Fatal(plan, err)
	}
	after, err := gocli.Prepare(s)
	if err != nil || after.Key != in.Key {
		t.Fatal("original changed", err)
	}
}

func TestIsolatedGet(t *testing.T) {
	testproxy.Start(t, nil)
	const replace = `replace example.com/local => "../本地 依赖"`
	src := strings.ReplaceAll(testproxy.Text+"// 保留注释 🧪\nrequire example.com/local v1.0.0\n"+replace+"\n", "\n", "\r\n")
	sum := strings.ReplaceAll(testproxy.Sum, "\n", "\r\n")
	s := testproxy.Module(t, src, sum)
	testproxy.Write(t, filepath.Dir(s.ModuleRoot), "本地 依赖/go.mod", "module example.com/local\n\ngo 1.23\n")
	in, err := gocli.Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	f, err := modfile.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	c := New(Policy{})
	plan, err := c.Plan(t.Context(), in, f, upgradeResult)
	if err != nil || !strings.Contains(plan.Mod, "v1.2.0") || !strings.Contains(plan.Mod, "保留注释 🧪") || !strings.Contains(plan.Sum, "v1.2.0 h1:") {
		t.Fatalf("%+v %v", plan, err)
	}
	if strings.Contains(strings.ReplaceAll(plan.Mod+plan.Sum, "\r\n", ""), "\n") {
		t.Fatal("lost CRLF")
	}
	if !strings.Contains(plan.Mod, replace) {
		t.Fatal("relative replacement changed", plan.Mod)
	}
	bad := upgradeResult
	bad.Candidate = "v1.9.0"
	if _, err = c.Plan(t.Context(), in, f, bad); err == nil {
		t.Fatal("missing version accepted")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 0*time.Second)
	defer cancel()
	if _, err = c.Plan(ctx, in, f, upgradeResult); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	check, err := gocli.Prepare(s)
	if err != nil || check.Key != in.Key {
		t.Fatal("original changed", err)
	}
	files, err := os.ReadDir(s.ModuleRoot)
	if err != nil || len(files) != 2 {
		t.Fatal("temporary files", files, err)
	}
	t.Logf("unchanged mod=%x sum=%x", in.Key.Mod, in.Key.Sum)
	if err = os.Remove(filepath.Join(s.ModuleRoot, "go.sum")); err != nil {
		t.Fatal(err)
	}
	missing, err := gocli.Prepare(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Plan(t.Context(), missing, f, upgradeResult); err != gocli.ErrUnsafe {
		t.Fatal(err)
	}
}
