package tunnel

import (
	"context"
	"net"
	"sync"
)

// Fake is a tunnel for tests: its connections arrive on a localhost port, and its state is whatever the test sets.
type Fake struct {
	listener net.Listener
	mu       sync.Mutex
	state    State
}

func NewFake() (*Fake, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return &Fake{listener: listener, state: State{Status: Up}}, nil
}

func (f *Fake) Listen(context.Context) (net.Listener, error) {
	return f.listener, nil
}

// URL is the address a test sends its requests to, standing in for the tunnel's public address.
func (f *Fake) URL() string {
	return "http://" + f.listener.Addr().String()
}

func (f *Fake) State() State {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state
}

func (f *Fake) SetState(state State) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = state
}

func (f *Fake) Close() error {
	return f.listener.Close()
}
