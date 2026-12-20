package tunnel_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/internal/testlog"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func newRunner(t *testing.T) *tunnel.Runner {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("through the tunnel")) })
	runner := tunnel.NewRunner(func(ctx context.Context, listener net.Listener) error {
		server := &http.Server{Handler: handler}
		stop := context.AfterFunc(ctx, func() { server.Close() })
		defer stop()
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}, testlog.New(t))
	t.Cleanup(runner.Stop)
	return runner
}

func newFake(t *testing.T, state tunnel.State) *tunnel.Fake {
	t.Helper()
	fake, err := tunnel.NewFake()
	if err != nil {
		t.Fatal(err)
	}
	fake.SetState(state)
	return fake
}

type failingTunnel struct{ err error }

func (f failingTunnel) Listen(context.Context) (net.Listener, error) { return nil, f.err }
func (f failingTunnel) State() tunnel.State                          { return tunnel.State{Status: tunnel.Reconnecting} }
func (f failingTunnel) URL() string                                  { return "https://name.ngrok-free.dev" }
func (f failingTunnel) Close() error                                 { return nil }

func TestRunnerWithoutATunnelIsOffAndNotConfigured(t *testing.T) {
	runner := newRunner(t)
	if got := runner.State(); got != (tunnel.State{Status: tunnel.Off, Reason: tunnel.ReasonNotConfigured}) {
		t.Errorf("state %+v", got)
	}
	if runner.URL() != "" {
		t.Errorf("URL %q", runner.URL())
	}
}

func TestRunnerServesThroughTheTunnelAndGivesItsAddressOnlyWhileUp(t *testing.T) {
	runner := newRunner(t)
	fake := newFake(t, tunnel.State{Status: tunnel.Up})
	runner.Start(fake)
	res, err := http.Get(fake.URL())
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if runner.URL() != fake.URL() {
		t.Errorf("URL %q, want %q", runner.URL(), fake.URL())
	}
	fake.SetState(tunnel.State{Status: tunnel.Reconnecting, Reason: "network down"})
	if got := runner.State(); got != (tunnel.State{Status: tunnel.Reconnecting, Reason: "network down"}) {
		t.Errorf("state %+v", got)
	}
	if runner.URL() != "" {
		t.Errorf("URL %q while reconnecting", runner.URL())
	}
}

func TestRunnerIsOffWithTheErrorWhenListenFails(t *testing.T) {
	runner := newRunner(t)
	runner.Start(failingTunnel{err: errors.New("endpoint is already online")})
	deadline := time.Now().Add(2 * time.Second)
	for runner.State().Status != tunnel.Off && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := runner.State(); got != (tunnel.State{Status: tunnel.Off, Reason: "endpoint is already online"}) {
		t.Errorf("state %+v", got)
	}
}

func TestRunnerClosesThePreviousTunnelBeforeTheNext(t *testing.T) {
	runner := newRunner(t)
	first := newFake(t, tunnel.State{Status: tunnel.Up})
	runner.Start(first)
	second := newFake(t, tunnel.State{Status: tunnel.Up})
	runner.Start(second)
	if _, err := http.Get(first.URL()); err == nil {
		t.Error("the first tunnel still serves")
	}
	res, err := http.Get(second.URL())
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	runner.Stop()
	if _, err := http.Get(second.URL()); err == nil {
		t.Error("the tunnel still serves after Stop")
	}
	if runner.State().Reason != tunnel.ReasonNotConfigured {
		t.Errorf("state %+v after Stop", runner.State())
	}
}
