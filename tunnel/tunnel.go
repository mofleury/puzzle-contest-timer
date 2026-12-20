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
)

type State struct {
	Status Status
	Reason string
}

type Tunnel interface {
	// Listen gives the listener on which the tunnel's connections arrive.
	Listen(ctx context.Context) (net.Listener, error)
	State() State
}
