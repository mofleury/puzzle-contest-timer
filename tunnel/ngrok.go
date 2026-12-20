package tunnel

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync"

	"golang.ngrok.com/ngrok/v2"
)

// Ngrok is the tunnel through ngrok's agent, on the account's fixed address. Its state follows the endpoint, not only
// the agent's connection: a second copy of the app has its agent connected while its endpoint is refused.
type Ngrok struct {
	authtoken string
	address   string
	log       *slog.Logger

	mu        sync.Mutex
	state     State
	agent     ngrok.Agent
	listening bool
	closed    bool
}

func NewNgrok(authtoken, address string, log *slog.Logger) *Ngrok {
	return &Ngrok{
		authtoken: authtoken,
		address:   address,
		log:       log,
		state:     State{Status: Reconnecting, Reason: ReasonConnecting},
	}
}

// Listen blocks until the endpoint is online. With a wrong authtoken the agent retries forever: the reason then
// carries its error (ERR_NGROK_4018), so a caller waits with its own timeout while watching State. The agent's
// session lasts as long as ctx, which therefore must not be a request's or a timeout's context.
func (n *Ngrok) Listen(ctx context.Context) (net.Listener, error) {
	agent, err := ngrok.NewAgent(
		ngrok.WithAuthtoken(n.authtoken),
		ngrok.WithEventHandler(n.onEvent),
		ngrok.WithLogger(n.log.With("component", "ngrok")),
	)
	if err != nil {
		n.setOff(err)
		return nil, err
	}
	n.mu.Lock()
	n.agent = agent
	closed := n.closed
	n.mu.Unlock()
	if closed {
		return nil, net.ErrClosed
	}
	listener, err := agent.Listen(ctx, ngrok.WithURL(n.address))
	if err != nil {
		n.setOff(err)
		agent.Disconnect()
		return nil, err
	}
	n.mu.Lock()
	n.listening = true
	if !n.closed {
		n.state = State{Status: Up}
	}
	n.mu.Unlock()
	go func() {
		<-listener.Done()
		n.mu.Lock()
		defer n.mu.Unlock()
		n.listening = false
		n.state = State{Status: Off, Reason: ReasonStopped}
	}()
	return listener, nil
}

func (n *Ngrok) onEvent(event ngrok.Event) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return
	}
	switch e := event.(type) {
	case *ngrok.EventAgentConnectSucceeded:
		if n.listening {
			n.state = State{Status: Up}
		}
	case *ngrok.EventAgentDisconnected:
		switch {
		case e.Error == nil || errors.Is(e.Error, context.Canceled):
		case hasNgrokCode(e.Error):
			// ngrok refused the agent (a wrong authtoken, a domain of another account): retrying will not help.
			n.state = State{Status: Off, Reason: e.Error.Error()}
		default:
			n.state = State{Status: Reconnecting, Reason: e.Error.Error()}
		}
	}
}

// hasNgrokCode tells whether the error comes from ngrok's service, which gives each of its errors an ERR_NGROK code.
func hasNgrokCode(err error) bool {
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) && coded.ErrorCode() != "" {
		return true
	}
	var wrapped ngrok.Error
	return errors.As(err, &wrapped) && wrapped.Code() != ""
}

func (n *Ngrok) setOff(err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.closed {
		n.state = State{Status: Off, Reason: err.Error()}
	}
}

func (n *Ngrok) State() State {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.state
}

func (n *Ngrok) URL() string {
	return n.address
}

// Close disconnects the agent, which frees the fixed address for the next tunnel.
func (n *Ngrok) Close() error {
	n.mu.Lock()
	agent := n.agent
	n.closed = true
	n.state = State{Status: Off, Reason: ReasonStopped}
	n.mu.Unlock()
	if agent == nil {
		return nil
	}
	return agent.Disconnect()
}
