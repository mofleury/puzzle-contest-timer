// Package tunnel is the public HTTPS route to the laptop, behind a small interface so that its provider can change
// and tests run without the internet.
package tunnel

import (
	"context"
	"net"
)

type Status string

const (
	Up           Status = "up"
	Reconnecting Status = "reconnecting"
	Off          Status = "off"
	// Unused is no tunnel at all: the app runs on the local network only.
	Unused Status = "unused"
)

// The app's own reasons; pages translate them. Any other reason is the provider's message, shown as it is.
const (
	ReasonConnecting = "connecting"
	ReasonStopped    = "stopped"
)

type State struct {
	Status Status
	Reason string
}

type Tunnel interface {
	// Listen gives the listener on which the tunnel's connections arrive. The tunnel stays open until ctx is done
	// or Close.
	Listen(ctx context.Context) (net.Listener, error)
	State() State
	// URL is the tunnel's public address.
	URL() string
	Close() error
}
