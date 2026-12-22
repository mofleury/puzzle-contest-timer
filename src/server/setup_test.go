package server_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func newFake(t *testing.T, state tunnel.State) *tunnel.Fake {
	t.Helper()
	fake, err := tunnel.NewFake()
	if err != nil {
		t.Fatal(err)
	}
	fake.SetState(state)
	return fake
}

// openWith makes Save and test open this tunnel.
func openWith(deps *server.Deps, t tunnel.Tunnel) {
	deps.Tunnel.Open = func(config.Config) tunnel.Tunnel { return t }
}

// failingTunnel's Listen fails at once, as ngrok's does when the endpoint is refused.
type failingTunnel struct{ err error }

func (f failingTunnel) Listen(context.Context) (net.Listener, error) { return nil, f.err }
func (f failingTunnel) State() tunnel.State                          { return tunnel.State{Status: tunnel.Reconnecting} }
func (f failingTunnel) URL() string                                  { return "https://name.ngrok-free.dev" }
func (f failingTunnel) Close() error                                 { return nil }

// getOnPort sends a GET as if it came in on 127.0.0.1:8080, so the local addresses carry that port.
func getOnPort(t *testing.T, router http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8080}))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func judgeLiveContest(t *testing.T, deps server.Deps) {
	t.Helper()
	setupContest(t, deps)
	record(t, deps, contest.JudgePinSet{Pin: "123456"})
}

func TestJudgesViewShowsTheTunnelStateAndItsJudgeQRCodeOnlyWhileUp(t *testing.T) {
	for _, tc := range []struct {
		state     tunnel.State
		wantTexts []string
		wantQR    bool
	}{
		{tunnel.State{Status: tunnel.Up}, []string{`<p class="tile-state">up</p>`, "Phones reach this laptop over the internet, at http://", `>Internet</button>`}, true},
		{tunnel.State{Status: tunnel.Reconnecting, Reason: "network unreachable"}, []string{`<p class="tile-state">reconnecting (network unreachable)</p>`, "it comes back on its own", `disabled>Internet (tunnel off)</button>`}, false},
		{tunnel.State{Status: tunnel.Off, Reason: "endpoint is already online"}, []string{`<p class="tile-state">off (endpoint is already online)</p>`, "Phones can reach this laptop only over the local network.", `data-open-dialog="tunnel-dialog">Set up the tunnel…</button>`}, false},
	} {
		t.Run(string(tc.state.Status), func(t *testing.T) {
			deps := newDeps(t)
			judgeLiveContest(t, deps)
			fake := newFake(t, tc.state)
			deps.Tunnel.Runner.Start(fake)
			res := getOnPort(t, server.NewLocalhostRouter(deps), "/judges")
			assertPage(t, res, http.StatusOK, tc.wantTexts...)
			tunnelLink := `<a href="` + fake.URL() + `/judge/#pin=123456">`
			if got := strings.Contains(res.Body.String(), tunnelLink); got != tc.wantQR {
				t.Errorf("tunnel judge link shown: %v, want %v:\n%s", got, tc.wantQR, pageInfo(t, res.Body))
			}
		})
	}
}

func TestWithoutConfigTheTunnelIsUnusedAndOnlyItsSetupIsOffered(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	res := get(t, server.NewLocalhostRouter(deps), "/judges/part/tiles")
	assertPage(t, res, http.StatusOK, `<section id="tunnel" class="panel tile ">`, `<p class="tile-state">No tunnel</p>`,
		"The app runs on the local network only.", "Set up the tunnel…")
	if strings.Contains(res.Body.String(), "/judges/tunnel/use") {
		t.Errorf("the tile offers to use a tunnel that is not set up:\n%s", pageInfo(t, res.Body))
	}
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges/part/tiles?lang=fr"), http.StatusOK,
		`<p class="tile-state">Sans tunnel</p>`, "L&#39;application fonctionne sur le réseau local uniquement.", "Configurer le tunnel…")
}

func TestTheTunnelTileTurnsTheTunnelOffAndBackOnKeepingNgroksSettings(t *testing.T) {
	deps := newDeps(t)
	setUp := config.Config{Authtoken: "token", Address: "https://name.ngrok-free.dev", UseTunnel: true, LocalPort: 8080}
	if err := deps.Tunnel.Config.Save(setUp); err != nil {
		t.Fatal(err)
	}
	opened := 0
	deps.Tunnel.Open = func(cfg config.Config) tunnel.Tunnel {
		opened++
		return newFake(t, tunnel.State{Status: tunnel.Up})
	}
	deps.Tunnel.Runner.Start(deps.Tunnel.Open(setUp))
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/judges/part/tiles"), http.StatusOK, `<input type="hidden" name="use" value="off"><button type="submit">Run without the tunnel</button>`)

	res := post(t, router, "/judges/tunnel/use", url.Values{"use": {"off"}})
	if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/judges#tunnel" {
		t.Fatalf("turning off answered %d to %q", res.Code, res.Header().Get("Location"))
	}
	if got := deps.Tunnel.Runner.State().Status; got != tunnel.Unused {
		t.Errorf("tunnel %s after turning it off", got)
	}
	kept := setUp
	kept.UseTunnel = false
	if saved, _ := deps.Tunnel.Config.Load(); saved != kept {
		t.Errorf("saved %+v, want %+v", saved, kept)
	}
	assertPage(t, get(t, router, "/judges/part/tiles"), http.StatusOK, `<input type="hidden" name="use" value="on"><button type="submit" class="primary">Use the tunnel</button>`)

	post(t, router, "/judges/tunnel/use", url.Values{"use": {"on"}})
	if got := deps.Tunnel.Runner.State().Status; got != tunnel.Up || opened != 2 {
		t.Errorf("tunnel %s, opened %d times, after turning it back on", got, opened)
	}
	if saved, _ := deps.Tunnel.Config.Load(); saved != setUp {
		t.Errorf("saved %+v, want %+v", saved, setUp)
	}
}

func TestTurningTheTunnelOnWithoutNgrokSettingsOpensNothing(t *testing.T) {
	deps := newDeps(t)
	deps.Tunnel.Open = func(cfg config.Config) tunnel.Tunnel {
		t.Error("a tunnel was opened without ngrok's settings")
		return newFake(t, tunnel.State{Status: tunnel.Up})
	}
	post(t, server.NewLocalhostRouter(deps), "/judges/tunnel/use", url.Values{"use": {"on"}})
	if got := deps.Tunnel.Runner.State().Status; got != tunnel.Unused {
		t.Errorf("tunnel %s", got)
	}
}

func TestJudgesViewLocalJudgeQRCodesCarryThePin(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	res := getOnPort(t, server.NewLocalhostRouter(deps), "/judges")
	assertPage(t, res, http.StatusOK, "Local network")
	local := regexp.MustCompile(`<a href="http://[0-9.]+:8080/judge/#pin=123456">`).FindAllString(res.Body.String(), -1)
	if len(local) == 0 {
		t.Fatalf("no local judge link with the PIN (this test needs the machine on a network):\n%s", pageInfo(t, res.Body))
	}
	if got := strings.Count(res.Body.String(), `<svg class="qr"`); got < len(local) {
		t.Errorf("%d QR codes for %d local judge links", got, len(local))
	}
}

func TestJudgeQRCodesAreOnlyOnTheJudgesView(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	for _, router := range []http.Handler{server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps)} {
		res := get(t, router, "/screen/")
		if strings.Contains(res.Body.String(), "pin=") {
			t.Errorf("the big screen carries the PIN:\n%s", pageInfo(t, res.Body))
		}
	}
	if res := get(t, server.NewLocalhostRouter(deps), "/setup"); strings.Contains(res.Body.String(), "#pin=") {
		t.Errorf("the setup page carries a judge link:\n%s", pageInfo(t, res.Body))
	}
}

func TestTunnelSetupIsOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges/tunnel"), http.StatusOK)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		if res := get(t, router, "/judges/tunnel"); res.Code != http.StatusNotFound {
			t.Errorf("GET /judges/tunnel answered %d", res.Code)
		}
		if res := post(t, router, "/judges/tunnel", url.Values{}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /judges/tunnel answered %d", res.Code)
		}
	}
}

func TestTunnelSetupDialogGuidesTheOrganizer(t *testing.T) {
	deps := newDeps(t)
	res := getOnPort(t, server.NewLocalhostRouter(deps), "/judges/tunnel")
	assertPage(t, res, http.StatusOK,
		`href="https://dashboard.ngrok.com/signup"`,
		`href="https://dashboard.ngrok.com/get-started/your-authtoken"`,
		`href="https://dashboard.ngrok.com/endpoints"`,
		`href="https://dashboard.ngrok.com/domains"`,
		"Keep this file private", deps.Tunnel.Config.Path(),
		`name="authtoken" type="password"`, "No authtoken saved yet.", `name="address"`,
		"Save and test the tunnel", "allow it on private networks", `id="tunnel-dialog" class="route-dialog tunnel-dialog" data-open-on-load`,
		"Open one of these addresses on a phone to test it")
	if !regexp.MustCompile(`<a href="http://[0-9.]+:8080/judge/">`).MatchString(res.Body.String()) {
		t.Errorf("no local judge address:\n%s", pageInfo(t, res.Body))
	}
	if strings.Contains(get(t, server.NewLocalhostRouter(deps), "/judges").Body.String(), "data-open-on-load") {
		t.Error("the tunnel dialog opens on its own on the plain view")
	}
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges/tunnel?lang=fr"), http.StatusOK,
		"Enregistrer et tester le tunnel", "réseaux privés", "Gardez ce fichier privé", deps.Tunnel.Config.Path())
}

func TestPhonePagesNeverShowTheConfigPath(t *testing.T) {
	deps := newDeps(t)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/", "/judge/", "/screen/", "/judges", "/judges/tunnel"} {
			if strings.Contains(get(t, router, path).Body.String(), deps.Tunnel.Config.Path()) {
				t.Errorf("%s shows the config path", path)
			}
		}
	}
}

func TestSaveAndTestWritesTheConfigAndShowsTheTunnelUp(t *testing.T) {
	deps := newDeps(t)
	openWith(&deps, newFake(t, tunnel.State{Status: tunnel.Up}))
	res := post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", url.Values{"authtoken": {"secret-token"}, "address": {"name.ngrok-free.dev/"}})
	assertPage(t, res, http.StatusOK, "The tunnel is up at https://name.ngrok-free.dev.", "An authtoken is saved.", `value="https://name.ngrok-free.dev"`)
	if strings.Contains(res.Body.String(), "secret-token") {
		t.Errorf("the page shows the authtoken:\n%s", pageInfo(t, res.Body))
	}
	saved, err := deps.Tunnel.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved != (config.Config{Authtoken: "secret-token", Address: "https://name.ngrok-free.dev", UseTunnel: true, LocalPort: 8080}) {
		t.Errorf("saved %+v", saved)
	}
	if deps.TunnelURL() == "" {
		t.Error("the tunnel address is not given to the pages while up")
	}
}

func TestSaveAndTestTimesOutWithATunnelThatNeverComesUp(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   string
	}{
		{tunnel.ReasonConnecting, "ngrok did not answer within 1 s. Check the laptop&#39;s internet connection"},
		{"ERR_NGROK_4018: authentication failed", "ngrok did not answer within 1 s. Its last message: ERR_NGROK_4018: authentication failed"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			deps := newDeps(t)
			deps.Tunnel.TestTimeout = 50 * time.Millisecond
			openWith(&deps, newFake(t, tunnel.State{Status: tunnel.Reconnecting, Reason: tc.reason}))
			started := time.Now()
			res := post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", url.Values{"authtoken": {"token"}, "address": {"https://name.ngrok-free.dev"}})
			assertPage(t, res, http.StatusOK, tc.want)
			if elapsed := time.Since(started); elapsed > time.Second {
				t.Errorf("Save and test took %v", elapsed)
			}
			if deps.TunnelURL() != "" {
				t.Error("tunnel address given while not up")
			}
		})
	}
}

func TestSaveAndTestShowsTheAgentsError(t *testing.T) {
	t.Run("state off", func(t *testing.T) {
		deps := newDeps(t)
		openWith(&deps, newFake(t, tunnel.State{Status: tunnel.Off, Reason: "endpoint https://name.ngrok-free.dev is already online"}))
		res := post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", url.Values{"authtoken": {"token"}, "address": {"https://name.ngrok-free.dev"}})
		assertPage(t, res, http.StatusOK, "The tunnel did not open: endpoint https://name.ngrok-free.dev is already online")
	})
	t.Run("listen fails", func(t *testing.T) {
		deps := newDeps(t)
		setupContest(t, deps)
		openWith(&deps, failingTunnel{err: errors.New("ERR_NGROK_8012: domain not reserved")})
		res := post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", url.Values{"authtoken": {"token"}, "address": {"https://name.ngrok-free.dev"}})
		assertPage(t, res, http.StatusOK, "The tunnel did not open: ERR_NGROK_8012: domain not reserved")
		assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges"), http.StatusOK, `<p class="tile-state">off (ERR_NGROK_8012: domain not reserved)</p>`)
	})
}

func TestSaveAndTestKeepsTheSavedAuthtokenWhenLeftEmpty(t *testing.T) {
	deps := newDeps(t)
	if err := deps.Tunnel.Config.Save(config.Config{Authtoken: "old-token", Address: "https://old.ngrok-free.dev", LocalPort: 9000}); err != nil {
		t.Fatal(err)
	}
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges/tunnel"), http.StatusOK, "An authtoken is saved.", `value="https://old.ngrok-free.dev"`)
	var opened config.Config
	deps.Tunnel.Open = func(cfg config.Config) tunnel.Tunnel {
		opened = cfg
		return newFake(t, tunnel.State{Status: tunnel.Up})
	}
	post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", url.Values{"authtoken": {""}, "address": {"https://new.ngrok-free.dev"}})
	want := config.Config{Authtoken: "old-token", Address: "https://new.ngrok-free.dev", UseTunnel: true, LocalPort: 9000}
	if opened != want {
		t.Errorf("opened %+v, want %+v", opened, want)
	}
}

func TestSaveAndTestRefusesAMissingAuthtokenOrAddress(t *testing.T) {
	for _, tc := range []struct {
		form url.Values
		want string
	}{
		{url.Values{"authtoken": {""}, "address": {"https://name.ngrok-free.dev"}}, "Paste your authtoken first."},
		{url.Values{"authtoken": {"token"}, "address": {""}}, "Paste your ngrok address"},
		{url.Values{"authtoken": {"token"}, "address": {"http://name.ngrok-free.dev"}}, "Paste your ngrok address"},
		{url.Values{"authtoken": {"token"}, "address": {"https://name.ngrok-free.dev/judge/"}}, "Paste your ngrok address"},
	} {
		deps := newDeps(t)
		deps.Tunnel.Open = func(config.Config) tunnel.Tunnel {
			t.Errorf("%v opened a tunnel", tc.form)
			return newFake(t, tunnel.State{Status: tunnel.Up})
		}
		assertPage(t, post(t, server.NewLocalhostRouter(deps), "/judges/tunnel", tc.form), http.StatusOK, tc.want)
		if saved, _ := deps.Tunnel.Config.Load(); saved.TunnelConfigured() {
			t.Errorf("%v saved %+v", tc.form, saved)
		}
	}
}
