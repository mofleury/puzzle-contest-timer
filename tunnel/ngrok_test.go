package tunnel

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"golang.ngrok.com/ngrok/v2"

	"github.com/mofleury/puzzle-contest-timer/internal/testlog"
)

// These tests feed the agent's events by hand: automated tests never reach ngrok.

type codedError struct{ code string }

func (e codedError) Error() string     { return e.code + ": refused" }
func (e codedError) ErrorCode() string { return e.code }

func TestNgrokStateFollowsTheAgentsEvents(t *testing.T) {
	n := NewNgrok("token", "https://name.ngrok-free.dev", testlog.New(t))
	if got := n.State(); got != (State{Status: Reconnecting, Reason: ReasonConnecting}) {
		t.Errorf("before Listen: %+v", got)
	}

	n.onEvent(&ngrok.EventAgentConnectSucceeded{})
	if got := n.State(); got.Status != Reconnecting {
		t.Errorf("agent connected without an endpoint: %+v, want still reconnecting", got)
	}

	n.onEvent(&ngrok.EventAgentDisconnected{Error: errors.New("dial tcp: network is unreachable")})
	if got := n.State(); got != (State{Status: Reconnecting, Reason: "dial tcp: network is unreachable"}) {
		t.Errorf("network error: %+v", got)
	}

	n.onEvent(&ngrok.EventAgentDisconnected{Error: fmt.Errorf("session: %w", codedError{code: "ERR_NGROK_4018"})})
	if got := n.State(); got != (State{Status: Off, Reason: "session: ERR_NGROK_4018: refused"}) {
		t.Errorf("refused by ngrok: %+v", got)
	}

	n.mu.Lock()
	n.listening = true
	n.mu.Unlock()
	n.onEvent(&ngrok.EventAgentConnectSucceeded{})
	if got := n.State(); got != (State{Status: Up}) {
		t.Errorf("reconnected with the endpoint: %+v", got)
	}

	n.onEvent(&ngrok.EventAgentDisconnected{Error: context.Canceled})
	n.onEvent(&ngrok.EventAgentDisconnected{})
	if got := n.State(); got != (State{Status: Up}) {
		t.Errorf("a closing session changed the state: %+v", got)
	}
}

func TestNgrokClosedStaysOff(t *testing.T) {
	n := NewNgrok("token", "https://name.ngrok-free.dev", testlog.New(t))
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	n.onEvent(&ngrok.EventAgentDisconnected{Error: errors.New("network down")})
	if got := n.State(); got != (State{Status: Off, Reason: ReasonStopped}) {
		t.Errorf("state %+v", got)
	}
	if _, err := n.Listen(context.Background()); err == nil {
		t.Error("a closed tunnel listened")
	}
	if n.URL() != "https://name.ngrok-free.dev" {
		t.Errorf("URL %q", n.URL())
	}
}
