package update

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/gocli"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
)

type Report struct {
	Key       gocli.Key // saved inputs that produced these candidates
	Results   []Result
	CheckedAt time.Time // last successful query, also on stale results
	ExpiresAt time.Time
	RetryAt   time.Time
	Err       error
	Hit       bool
}

type entry struct {
	report    Report
	attempted time.Time
	delay     time.Duration
}

func (e entry) reusable(now time.Time, force bool) bool {
	if now.Before(e.report.RetryAt) {
		return true
	}
	// Manual checks bypass the positive TTL but cannot spawn a burst.
	return e.report.Err == nil && now.Before(e.report.ExpiresAt) && (!force || now.Sub(e.attempted) < time.Second)
}

type flight struct {
	key    gocli.Key
	done   chan struct{}
	cancel context.CancelFunc
	users  int
	report Report
}

type Checker struct {
	policy  Policy
	mu      sync.Mutex
	active  map[string]*flight
	cache   map[gocli.Key]entry
	slots   chan struct{}
	workers sync.WaitGroup
	timeout time.Duration
	now     func() time.Time
	list    func(context.Context, gocli.Input, *modfile.File) (gocli.Modules, error)
}

const DefaultInterval = 30 * time.Minute

func New(policy Policy) *Checker {
	if policy.Interval <= 0 {
		policy.Interval = DefaultInterval
	}
	return &Checker{
		active: make(map[string]*flight), cache: make(map[gocli.Key]entry),
		slots: make(chan struct{}, 2), timeout: time.Minute,
		now: time.Now, policy: policy,
		list: func(ctx context.Context, in gocli.Input, f *modfile.File) (gocli.Modules, error) {
			return gocli.List(ctx, in, f, policy.Indirect, policy.allowPrerelease)
		},
	}
}

// Wait is used after the session has canceled and joined its callers.
func (c *Checker) Wait() { c.workers.Wait() }

// Check runs on a document worker, never on the LSP reader. The shared task
// owns its own context so closing its first subscriber cannot cancel a peer.
func (c *Checker) Check(ctx context.Context, s document.Snapshot, f *modfile.File, force bool) Report {
	for ctx.Err() == nil {
		in, err := gocli.Prepare(s)
		if err != nil {
			return Report{Err: err}
		}
		key := in.Key
		c.mu.Lock()
		prev := c.cache[key]
		now := c.now()
		job := c.active[key.Root]
		if job == nil && prev.reusable(now, force) {
			c.mu.Unlock()
			r := prev.report
			r.Hit = true
			return r
		}
		if job != nil && (job.key != key || job.users == 0) {
			// Serialize different revisions of a module, including CLI cleanup.
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return Report{Err: ctx.Err()}
			case <-job.done:
				continue
			}
		}
		if job == nil {
			work, cancel := context.WithCancel(context.Background())
			job = &flight{key: key, done: make(chan struct{}), cancel: cancel}
			c.active[key.Root] = job
			c.workers.Add(1)
			go c.run(work, job, s, f, in, prev)
		}
		job.users++
		c.mu.Unlock()
		select {
		case <-job.done:
			return job.report
		case <-ctx.Done():
			c.mu.Lock()
			job.users--
			if job.users == 0 {
				job.cancel()
			}
			c.mu.Unlock()
			return Report{Err: ctx.Err()}
		}
	}
	return Report{Err: ctx.Err()}
}

func (c *Checker) run(ctx context.Context, job *flight, s document.Snapshot, f *modfile.File, in gocli.Input, prev entry) {
	defer c.workers.Done()
	defer job.cancel()
	var mods gocli.Modules
	var err error
	select {
	case c.slots <- struct{}{}:
		query, cancel := context.WithTimeout(ctx, c.timeout)
		mods, err = c.list(query, in, f)
		if query.Err() != nil {
			err = query.Err()
		}
		cancel()
		<-c.slots
	case <-ctx.Done():
		err = ctx.Err()
	}
	if ctx.Err() == nil {
		// A save, go.sum edit or environment change during the command
		// invalidates even a successful CLI response.
		current, e := gocli.Prepare(s)
		if e != nil || current.Key != in.Key {
			err = gocli.ErrDirty
		}
	}
	var results []Result
	if err == nil {
		results = evaluate(f, mods, c.policy)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	defer close(job.done)
	delete(c.active, in.Key.Root)
	if ctx.Err() != nil {
		job.report = Report{Err: ctx.Err()}
		return
	}
	now := c.now()
	next := entry{attempted: now, report: Report{Key: in.Key, Err: err}}
	switch {
	case err == nil:
		next.report.CheckedAt = now
		next.report.ExpiresAt = now.Add(c.policy.Interval)
		next.report.Results = results
	case retryable(err):
		next.delay = min(5*time.Minute, max(30*time.Second, 2*prev.delay))
		next.report.RetryAt = now.Add(next.delay)
		next.report.CheckedAt = prev.report.CheckedAt
		next.report.ExpiresAt = prev.report.ExpiresAt
		next.report.Results = prev.report.Results
	default:
		delete(c.cache, in.Key)
		job.report = next.report
		return
	}
	if _, exists := c.cache[in.Key]; !exists && len(c.cache) >= 128 {
		var oldest gocli.Key
		for k, v := range c.cache {
			if oldest.Root == "" || v.attempted.Before(c.cache[oldest].attempted) {
				oldest = k
			}
		}
		delete(c.cache, oldest)
	}
	c.cache[in.Key] = next
	job.report = next.report
}

func retryable(err error) bool {
	return errors.Is(err, gocli.ErrProxy) || errors.Is(err, gocli.ErrIncomplete) || errors.Is(err, context.DeadlineExceeded)
}
