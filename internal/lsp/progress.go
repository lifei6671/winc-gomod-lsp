package lsp

import (
	"context"
	"strconv"
	"time"

	"github.com/sourcegraph/jsonrpc2"
)

// Each operation owns a token. Winc keeps earlier tasks visible when a later
// one ends. Never wait for a client reply on the worker or the RPC reader.
func (s *server) progress(ctx context.Context, c *jsonrpc2.Conn, title string) func() {
	if !s.workDone {
		return func() {}
	}
	work, finish := context.WithCancel(ctx)
	// Serialize registration with stop, even for workers still resolving a file.
	s.mu.Lock()
	if s.shutdown || work.Err() != nil {
		s.mu.Unlock()
		return finish
	}
	s.progressTasks.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.progressTasks.Done()
		if !waitFor(work, 300*time.Millisecond) {
			return
		}
		token := "gomod-" + strconv.FormatUint(s.progressID.Add(1), 10)
		// A client can acknowledge create after the task finishes or closes.
		create, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		err := c.Call(create, "window/workDoneProgress/create", object{"token": token}, nil)
		cancel()
		if err != nil {
			return
		}
		// A cancelled check still needs to close its progress indicator.
		send := func(value object) error {
			return c.Notify(context.WithoutCancel(ctx), "$/progress", object{"token": token, "value": value})
		}
		if work.Err() == nil {
			if send(object{"kind": "begin", "title": title}) != nil {
				return
			}
			<-work.Done()
		}
		_ = send(object{"kind": "end"})
	}()
	return finish
}
