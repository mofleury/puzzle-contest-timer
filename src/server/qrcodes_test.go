package server

import (
	"net"
	"slices"
	"testing"
)

func TestRoutedFirst(t *testing.T) {
	wsl, wifi, docker := net.ParseIP("172.22.0.1"), net.ParseIP("192.168.1.15"), net.ParseIP("172.17.0.1")
	tests := []struct {
		name   string
		ips    []net.IP
		routed net.IP
		want   []net.IP
	}{
		{"routed moves first", []net.IP{wsl, docker, wifi}, wifi, []net.IP{wifi, wsl, docker}},
		{"already first", []net.IP{wifi, wsl}, wifi, []net.IP{wifi, wsl}},
		{"no default route", []net.IP{wsl, wifi}, nil, []net.IP{wsl, wifi}},
		{"routed not listed", []net.IP{wsl, wifi}, net.ParseIP("10.0.0.5"), []net.IP{wsl, wifi}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := routedFirst(tt.ips, tt.routed)
			if !slices.EqualFunc(got, tt.want, net.IP.Equal) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
