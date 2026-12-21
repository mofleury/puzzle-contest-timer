package server

import (
	"fmt"
	"html/template"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"rsc.io/qr"
)

// QR codes of links, and the laptop's local addresses they point to.

type qrLink struct {
	URL string
	QR  template.HTML
}

func newQRLink(link string) (qrLink, error) {
	svg, err := qrSVG(link)
	return qrLink{URL: link, QR: svg}, err
}

// localPortOf is the port the request came in on: the local network listener shares it.
func localPortOf(r *http.Request) string {
	if addr, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok {
		return strconv.Itoa(addr.Port)
	}
	if _, port, err := net.SplitHostPort(r.Host); err == nil {
		return port
	}
	return "80"
}

// localNetworkIPs are the laptop's IPv4 addresses that another device on the same network can reach, the most likely
// one first.
func localNetworkIPs() []net.IP {
	return routedFirst(lanIPs(), routedIP())
}

func lanIPs() []net.IP {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var ips []net.IP
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP.To4()
		if ip != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
			ips = append(ips, ip)
		}
	}
	return ips
}

// routedIP is the address the default route goes out from, nil without one. Virtual adapters (WSL, Hyper-V, Docker)
// have addresses phones cannot reach but rarely carry the default route. Dialing UDP sends no packet.
func routedIP() net.IP {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return nil
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP
}

func routedFirst(ips []net.IP, routed net.IP) []net.IP {
	i := slices.IndexFunc(ips, routed.Equal)
	if i <= 0 {
		return ips
	}
	return slices.Concat(ips[i:i+1], ips[:i], ips[i+1:])
}

// qrSVG draws the QR code of the text as one SVG path, one unit per module, with the 4-module quiet zone the
// standard asks for so phone cameras find it.
func qrSVG(text string) (template.HTML, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	const quiet = 4
	side := code.Size + 2*quiet
	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}
	return template.HTML(fmt.Sprintf(
		`<svg class="qr" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="%d" height="%d" fill="#fff"/><path d="%s" fill="#000"/></svg>`,
		side, side, side, side, path.String())), nil
}
