package tunnel

import (
	"context"
	"log/slog"
	"net"
	"sync"
)

// Runner keeps at most one tunnel open and serves the tunnel's connections through it. Starting a tunnel closes the
// previous one first, so both never ask for the same fixed address at once.
type Runner struct {
	serve func(ctx context.Context, listener net.Listener) error
	log   *slog.Logger

	// lifecycle makes each Start or Stop finish before the next one begins.
	lifecycle sync.Mutex
	mu        sync.Mutex
	current   Tunnel
	failure   error
	cancel    context.CancelFunc
	done      chan struct{}
}

// NewRunner serves each tunnel's listener with serve, which must return once its ctx is done.
func NewRunner(serve func(ctx context.Context, listener net.Listener) error, log *slog.Logger) *Runner {
	return &Runner{serve: serve, log: log}
}

// Start closes the open tunnel, if any, and opens this one in the background.
func (r *Runner) Start(t Tunnel) {
	r.lifecycle.Lock()
	defer r.lifecycle.Unlock()
	r.closeCurrent()
	// The tunnel lives as long as this context: a caller's request or timeout must not end it.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	r.mu.Lock()
	r.current, r.failure, r.cancel, r.done = t, nil, cancel, done
	r.mu.Unlock()
	go func() {
		defer close(done)
		listener, err := t.Listen(ctx)
		if err == nil {
			err = r.serve(ctx, listener)
		}
		if err != nil && ctx.Err() == nil {
			r.log.Warn("the tunnel is off", "err", err)
			r.mu.Lock()
			r.failure = err
			r.mu.Unlock()
		}
	}()
}

// Stop closes the open tunnel, if any, and waits until it no longer serves.
func (r *Runner) Stop() {
	r.lifecycle.Lock()
	defer r.lifecycle.Unlock()
	r.closeCurrent()
	r.mu.Lock()
	r.current = nil
	r.mu.Unlock()
}

func (r *Runner) closeCurrent() {
	r.mu.Lock()
	current, cancel, done := r.current, r.cancel, r.done
	r.mu.Unlock()
	if current == nil {
		return
	}
	cancel()
	current.Close()
	<-done
}

func (r *Runner) State() State {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.current == nil:
		return State{Status: Off, Reason: ReasonNotConfigured}
	case r.failure != nil:
		state := r.current.State()
		if state.Status != Off {
			state = State{Status: Off, Reason: r.failure.Error()}
		}
		return state
	}
	return r.current.State()
}

// URL is the open tunnel's public address while it is up, else "".
func (r *Runner) URL() string {
	if r.State().Status != Up {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		return ""
	}
	return r.current.URL()
}
