package update

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/testproxy"
)

func setup(t *testing.T) (*Checker, document.Snapshot, *modfile.File) {
	t.Helper()
	t.Setenv("GOENV", "off")
	s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
	f, e := modfile.Parse(s.Text())
	if e != nil {
		t.Fatal(e)
	}
	c := New(Policy{})
	t.Cleanup(c.Wait)
	return c, s, f
}

func TestCacheRetryAndIsolation(t *testing.T) {
	c, s, f := setup(t)
	now := time.Now()
	c.now = func() time.Time { return now }
	var failure error
	calls := 0
	c.list = func(context.Context, gocli.Input, *modfile.File) (gocli.Modules, error) {
		calls++
		const p = "example.com/lib"
		return gocli.Modules{p: {Path: p, Version: "v1.0.0", Update: &gocli.Module{Path: p, Version: "v1.2.0"}}}, failure
	}
	check := func(force bool) Report { return c.Check(t.Context(), s, f, force) }
	first := check(false)
	if first.Err != nil || first.Results[0].Candidate != "v1.2.0" || !check(false).Hit || calls != 1 {
		t.Fatal(first, calls)
	}
	now = now.Add(2 * time.Second)
	if check(true).Hit || calls != 2 {
		t.Fatal("manual bypass")
	}
	now = now.Add(30 * time.Minute)
	failure = gocli.ErrProxy
	for _, delay := range []int{30, 60, 120, 240, 300, 300} {
		r := check(false)
		if r.Hit || r.Err != failure || r.RetryAt.Sub(now) != time.Duration(delay)*time.Second || r.Results[0].Candidate != "v1.2.0" || !check(true).Hit {
			t.Fatal(r)
		}
		now = r.RetryAt
	}
	failure = nil
	if r := check(false); r.Err != nil || r.Hit || !r.RetryAt.IsZero() {
		t.Fatal(r)
	}
	miss := func() {
		t.Helper()
		if r := check(false); r.Hit || r.Err != nil {
			t.Fatal(r)
		}
	}
	t.Setenv("GOPRIVATE", "example.com")
	miss()
	envFile := filepath.Join(t.TempDir(), "env")
	t.Setenv("GOENV", envFile)
	miss()
	testproxy.Write(t, filepath.Dir(envFile), "env", "GOPROXY=off\n")
	miss()
	testproxy.Write(t, s.ModuleRoot, "go.sum", "")
	miss()
	if err := os.Remove(filepath.Join(s.ModuleRoot, "go.sum")); err != nil {
		t.Fatal(err)
	}
	miss()
	s = testproxy.Module(t, testproxy.Text, "")
	miss()
	for i := 0; i < 130; i++ {
		testproxy.Write(t, s.ModuleRoot, "go.sum", string(rune('a'+i)))
		miss()
	}
	if len(c.cache) != 128 {
		t.Fatal(len(c.cache))
	}
}

func TestSharedCancellation(t *testing.T) {
	c, s, f := setup(t)
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	c.list = func(ctx context.Context, _ gocli.Input, _ *modfile.File) (gocli.Modules, error) {
		started <- struct{}{}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return nil, nil
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	out := make(chan Report, 2)
	go func() { out <- c.Check(ctx, s, f, false) }()
	<-started
	go func() { out <- c.Check(t.Context(), s, f, false) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		c.mu.Lock()
		users := c.active[s.ModuleRoot].users
		c.mu.Unlock()
		if users == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("request not shared")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	if r := <-out; r.Err != context.Canceled {
		t.Fatal(r)
	}
	close(release)
	if r := <-out; r.Err != nil || len(started) != 0 {
		t.Fatal(r)
	}
}

func TestConcurrencyAndLastCancellation(t *testing.T) {
	c, _, f := setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var running atomic.Int32
	started := make(chan struct{}, 10)
	c.list = func(ctx context.Context, _ gocli.Input, _ *modfile.File) (gocli.Modules, error) {
		if running.Add(1) > 2 {
			t.Error("too many processes")
		}
		defer running.Add(-1)
		started <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	done := make(chan Report, 10)
	for range 10 {
		s := testproxy.Module(t, testproxy.Text, testproxy.Sum)
		go func() { done <- c.Check(ctx, s, f, false) }()
	}
	<-started
	<-started
	cancel()
	for range 10 {
		if r := <-done; r.Err != context.Canceled {
			t.Fatal(r)
		}
	}
	c.Wait()
	if running.Load() != 0 || len(c.cache) != 0 || len(c.active) != 0 {
		t.Fatal("leaked flight")
	}
}

func TestDeadlineAndConcurrentEdit(t *testing.T) {
	c, s, f := setup(t)
	c.timeout = 20 * time.Millisecond
	c.list = func(ctx context.Context, _ gocli.Input, _ *modfile.File) (gocli.Modules, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if r := c.Check(t.Context(), s, f, false); r.Err != context.DeadlineExceeded || r.RetryAt.IsZero() {
		t.Fatal(r)
	}
	testproxy.Write(t, s.ModuleRoot, "go.sum", "new")
	c.list = func(ctx context.Context, _ gocli.Input, _ *modfile.File) (gocli.Modules, error) {
		return nil, os.WriteFile(filepath.Join(s.ModuleRoot, "go.sum"), []byte("concurrent"), 0600)
	}
	if r := c.Check(t.Context(), s, f, false); r.Err != gocli.ErrDirty || len(r.Results) != 0 {
		t.Fatal(r)
	}
}
