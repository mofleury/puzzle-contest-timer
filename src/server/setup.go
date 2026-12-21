package server

import (
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// The tunnel's state and its setup, a dialog of the judges and devices view (localhost only).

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
	Up           bool
	Off          bool
	Reconnecting bool
	Unused       bool
	// SetUp tells whether ngrok's settings are saved, so the tunnel can be used without the setup dialog.
	SetUp  bool
	Text   string
	Reason string
}

func (h handlers) tunnelState(lang string) tunnelStateView {
	state := h.Tunnel.Runner.State()
	return tunnelStateView{
		Up:           state.Status == tunnel.Up,
		Off:          state.Status == tunnel.Off,
		Reconnecting: state.Status == tunnel.Reconnecting,
		Unused:       state.Status == tunnel.Unused,
		SetUp:        h.loadConfig().TunnelConfigured(),
		Text:         h.translate(lang, "tunnel.status."+string(state.Status)),
		Reason:       h.tunnelReason(lang, state.Reason),
	}
}

func (h handlers) tunnelReason(lang, reason string) string {
	switch reason {
	case tunnel.ReasonConnecting, tunnel.ReasonStopped:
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

func (h handlers) loadConfig() config.Config {
	cfg, err := h.Tunnel.Config.Load()
	if err != nil {
		h.Log.Warn("cannot read the config, using the default one", "err", err)
	}
	return cfg
}

// useTunnel turns the tunnel on or off for the app, keeping ngrok's settings either way. Turning it on without them
// saves the wish only: Save and test opens the tunnel once they are given.
func (h handlers) useTunnel(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadConfig()
	cfg.UseTunnel = r.FormValue("use") == "on"
	if err := h.Tunnel.Config.Save(cfg); err != nil {
		h.Log.Error("cannot save the config", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if cfg.OpensTunnel() {
		h.Tunnel.Runner.Start(h.Tunnel.Open(cfg))
	} else {
		h.Tunnel.Runner.Stop()
	}
	http.Redirect(w, r, "/judges#tunnel", http.StatusSeeOther)
}

// saveAndTestTunnel turns the tunnel on, writes the config, opens its tunnel in place of the open one and waits until
// the tunnel is up, off, or the test times out; the judges and devices view comes back with the tunnel dialog open on
// the outcome. The authtoken is kept when its field is left empty, since the page never shows it.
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
	refused := func(key string) {
		h.renderJudges(w, r, lang, tunnelForm{Open: true, Address: r.FormValue("address"), Error: h.translate(lang, key)})
	}
	switch {
	case cfg.Authtoken == "":
		refused("tunnel_setup.error_authtoken")
		return
	case !addressOK:
		refused("tunnel_setup.error_address")
		return
	}
	cfg.UseTunnel = true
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
	h.renderJudges(w, r, lang, tunnelForm{Open: true, Result: result})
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
