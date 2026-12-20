package server

import (
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// The tunnel setup page (localhost only), and the tunnel state and judges' QR codes the Live page shows.

// TunnelSetup is the tunnel route and its settings.
type TunnelSetup struct {
	Runner *tunnel.Runner
	Config config.File
	// Open makes the tunnel a config names: ngrok in the app, a fake in tests.
	Open func(config.Config) tunnel.Tunnel
	// TestTimeout bounds Save and test, since ngrok's agent retries a wrong authtoken forever.
	TestTimeout time.Duration
}

type tunnelStateView struct {
	Up     bool
	Off    bool
	Text   string
	Reason string
}

func (h handlers) tunnelState(lang string) tunnelStateView {
	state := h.Tunnel.Runner.State()
	return tunnelStateView{
		Up:     state.Status == tunnel.Up,
		Off:    state.Status == tunnel.Off,
		Text:   h.translate(lang, "tunnel.status."+string(state.Status)),
		Reason: h.tunnelReason(lang, state.Reason),
	}
}

func (h handlers) tunnelReason(lang, reason string) string {
	switch reason {
	case tunnel.ReasonNotConfigured, tunnel.ReasonConnecting, tunnel.ReasonStopped:
		return h.translate(lang, "tunnel.reason."+reason)
	}
	return reason
}

func (h handlers) translate(lang, key string, args ...any) string {
	text, err := h.Web.Translate(lang, key, args...)
	if err != nil {
		h.Log.Error("cannot translate", "key", key, "err", err)
	}
	return text
}

// judgeLinks are the Live page's QR codes that open the judge page with the PIN filled in.
type judgeLinks struct {
	Tunnel *qrLink
	Local  []qrLink
}

func (h handlers) judgeLinks(r *http.Request, pin string) (judgeLinks, error) {
	var links judgeLinks
	if pin == "" {
		return links, nil
	}
	fragment := "#" + url.Values{"pin": {pin}}.Encode()
	for _, address := range localJudgeAddresses(r) {
		link, err := newQRLink(address + fragment)
		if err != nil {
			return links, err
		}
		links.Local = append(links.Local, link)
	}
	if tunnelURL := h.TunnelURL(); tunnelURL != "" && h.Tunnel.Runner.State().Status == tunnel.Up {
		link, err := newQRLink(strings.TrimSuffix(tunnelURL, "/") + "/judge/" + fragment)
		if err != nil {
			return links, err
		}
		links.Tunnel = &link
	}
	return links, nil
}

func localJudgeAddresses(r *http.Request) []string {
	var addresses []string
	port := localPortOf(r)
	for _, ip := range localNetworkIPs() {
		addresses = append(addresses, "http://"+net.JoinHostPort(ip.String(), port)+"/judge/")
	}
	return addresses
}

type tunnelSetupView struct {
	Header       headerView
	AuthtokenSet bool
	Address      string
	State        tunnelStateView
	LocalLinks   []string
	Result       *tunnelTestResult
	Error        string
}

type tunnelTestResult struct {
	Up      bool
	Message string
}

func (h handlers) tunnelSetupPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	cfg := h.loadConfig()
	h.renderTunnelSetup(w, r, lang, cfg, nil, "")
}

func (h handlers) loadConfig() config.Config {
	cfg, err := h.Tunnel.Config.Load()
	if err != nil {
		h.Log.Warn("cannot read the config, using the default one", "err", err)
	}
	return cfg
}

func (h handlers) renderTunnelSetup(w http.ResponseWriter, r *http.Request, lang string, cfg config.Config, result *tunnelTestResult, formError string) {
	h.render(w, lang, "tunnel_setup", tunnelSetupView{
		Header:       h.header(lang, r, viewJudges),
		AuthtokenSet: cfg.Authtoken != "",
		Address:      cfg.Address,
		State:        h.tunnelState(lang),
		LocalLinks:   localJudgeAddresses(r),
		Result:       result,
		Error:        formError,
	})
}

// saveAndTestTunnel writes the config, opens its tunnel in place of the open one and waits until the tunnel is up,
// off, or the test times out. The authtoken is kept when its field is left empty, since the page never shows it.
func (h handlers) saveAndTestTunnel(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	cfg := h.loadConfig()
	if authtoken := strings.TrimSpace(r.FormValue("authtoken")); authtoken != "" {
		cfg.Authtoken = authtoken
	}
	address, addressOK := tunnelAddress(r.FormValue("address"))
	if addressOK {
		cfg.Address = address
	}
	switch {
	case cfg.Authtoken == "":
		h.renderTunnelSetup(w, r, lang, cfg, nil, h.translate(lang, "tunnel_setup.error_authtoken"))
		return
	case !addressOK:
		h.renderTunnelSetup(w, r, lang, cfg, nil, h.translate(lang, "tunnel_setup.error_address"))
		return
	}
	if err := h.Tunnel.Config.Save(cfg); err != nil {
		h.Log.Error("cannot save the config", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h.Tunnel.Runner.Start(h.Tunnel.Open(cfg))
	state, timedOut := waitForTunnel(r, h.Tunnel.Runner, h.Tunnel.TestTimeout)
	seconds := strconv.Itoa(int(math.Ceil(h.Tunnel.TestTimeout.Seconds())))
	result := &tunnelTestResult{Up: state.Status == tunnel.Up}
	switch {
	case result.Up:
		result.Message = h.translate(lang, "tunnel_setup.result_up", "address", cfg.Address)
	case !timedOut:
		result.Message = h.translate(lang, "tunnel_setup.result_off", "reason", h.tunnelReason(lang, state.Reason))
	case state.Reason == "" || state.Reason == tunnel.ReasonConnecting:
		result.Message = h.translate(lang, "tunnel_setup.result_timeout", "seconds", seconds)
	default:
		result.Message = h.translate(lang, "tunnel_setup.result_timeout_reason",
			"seconds", seconds, "reason", h.tunnelReason(lang, state.Reason))
	}
	h.renderTunnelSetup(w, r, lang, cfg, result, "")
}

// tunnelAddress reads the fixed address as https://host, the scheme added if the organizer pasted only the host.
func tunnelAddress(text string) (string, bool) {
	text = strings.TrimRight(strings.TrimSpace(text), "/")
	if text == "" {
		return "", false
	}
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" {
		return "", false
	}
	return parsed.Scheme + "://" + parsed.Host, true
}

func waitForTunnel(r *http.Request, runner *tunnel.Runner, timeout time.Duration) (state tunnel.State, timedOut bool) {
	deadline := time.After(timeout)
	poll := time.NewTicker(max(time.Millisecond, min(100*time.Millisecond, timeout/10)))
	defer poll.Stop()
	for {
		state = runner.State()
		if state.Status != tunnel.Reconnecting {
			return state, false
		}
		select {
		case <-deadline:
			state = runner.State()
			return state, state.Status == tunnel.Reconnecting
		case <-r.Context().Done():
			return state, true
		case <-poll.C:
		}
	}
}
