package server_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func TestASignInKeepsTheRouteItCameByAndTheTableShowsIt(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	lea := signedIn(t, server.NewTunnelRouter(deps), "Léa")
	paul := signedIn(t, server.NewLocalNetworkRouter(deps), "Paul")
	state := deps.Contests.Current().State()
	if got := state.Judges[lea.JudgeID].Route; got != contest.RouteInternet {
		t.Errorf("Léa's route %q, want internet", got)
	}
	if got := state.Judges[paul.JudgeID].Route; got != contest.RouteLocal {
		t.Errorf("Paul's route %q, want local", got)
	}
	res := get(t, server.NewLocalhostRouter(deps), "/judges/part/table")
	assertPage(t, res, http.StatusOK, "Judges (2 signed in)", "over the internet · signed in at", "over the local network · signed in at", "Nothing yet")
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges/part/table?lang=fr"), http.StatusOK,
		"Juges (2 connectés)", "par internet · connecté à", "Arrivées et comptages", "Dernier envoi")
}

func TestJudgesTableShowsTheLastMessageAsATimeAgo(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(time.Minute), Judge: "j1"},
	)
	res := get(t, server.NewLocalhostRouter(deps), "/judges/part/table")
	assertPage(t, res, http.StatusOK, "Judges (1 signed in)")
	if !regexp.MustCompile(`<td>\d s ago</td>`).MatchString(res.Body.String()) {
		t.Errorf("no last message as seconds ago:\n%s", res.Body)
	}
	for _, silent := range []string{"silent", "Silent", "nothing received"} {
		if strings.Contains(res.Body.String(), silent) {
			t.Errorf("the table has a silent judge status %q:\n%s", silent, res.Body)
		}
	}
}

func TestSignOutAndNewPinAskFirstAndSayWhatHappensToThePhones(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	signedIn(t, server.NewTunnelRouter(deps), "Léa")
	res := get(t, server.NewLocalhostRouter(deps), "/judges")
	assertPage(t, res, http.StatusOK,
		"Sign out…", "Sign Léa out?", "Their phone can send nothing until they sign in again.", "Keep signed in", "Sign Léa out</button>",
		"New PIN…", "Change the judge PIN?", "The QR codes change", "Keep "+testPin, "Change the PIN")
	if strings.Count(res.Body.String(), `action="/judges/pin"`) != 1 || !strings.Contains(res.Body.String(), `<dialog id="pin-dialog"`) {
		t.Errorf("New PIN is not behind its dialog:\n%s", res.Body)
	}
}

func TestJudgesDisplayShowsOneCodeAtATimeInternetFirst(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	fake := newFake(t, tunnel.State{Status: tunnel.Reconnecting})
	deps.Tunnel.Runner.Start(fake)
	page := between(getOnPort(t, server.NewLocalhostRouter(deps), "/judges").Body.String(), `<dialog id="judges-display"`, `</dialog>`)
	if strings.Index(page, `data-route="internet"`) > strings.Index(page, `data-route="local-0"`) {
		t.Errorf("internet is not the first route:\n%s", page)
	}
	assertContains(t, page, `disabled>Internet (tunnel off)</button>`, `data-route="local-0" aria-pressed="true"`,
		"Judges: scan this code", "No camera: PIN 123456", "No judge signed in yet.")
	if got := strings.Count(page, "<figure") - strings.Count(page, "hidden>"); got != 1 {
		t.Errorf("%d codes shown at once, want 1:\n%s", got, page)
	}

	fake.SetState(tunnel.State{Status: tunnel.Up})
	page = between(getOnPort(t, server.NewLocalhostRouter(deps), "/judges").Body.String(), `<dialog id="judges-display"`, `</dialog>`)
	assertContains(t, page, `data-route="internet" aria-pressed="true">Internet</button>`, `<a href="`+fake.URL()+`/judge/#pin=123456">`)
}

func TestWithoutTheTunnelTheCodesOfferOnlyTheLocalNetwork(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	record(t, deps, contest.ScreenKeyCreated{Key: screenKey})
	body := getOnPort(t, server.NewLocalhostRouter(deps), "/judges").Body.String()
	for _, dialog := range []string{`<dialog id="judges-display"`, `<dialog id="screen-dialog"`} {
		page := between(body, dialog, `</dialog>`)
		assertContains(t, page, `data-route="local-0" aria-pressed="true"`)
		for _, internet := range []string{`data-route="internet"`, "Internet", screenKey, "Keep this link private"} {
			if strings.Contains(page, internet) {
				t.Errorf("%s offers the internet (%q) without the tunnel:\n%s", dialog, internet, page)
			}
		}
	}
}

func TestBigScreenTileSaysWhetherAScreenIsShowing(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	admin := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, admin, "/judges/part/tiles"), http.StatusOK, "Not showing", `href="/screen/" target="_blank">Open on this laptop</a>`, "On another device…")
	get(t, server.NewLocalNetworkRouter(deps), "/screen/ranking")
	assertPage(t, get(t, admin, "/judges/part/tiles"), http.StatusOK, "Showing · over the local network · ")
	assertPage(t, get(t, admin, "/judges/part/tiles?lang=fr"), http.StatusOK, "Affiché · par le réseau local · il y a ")
}

func TestSetupNoLongerHoldsWhatJudgesAndDevicesTook(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	record(t, deps, contest.JudgePinSet{Pin: "123456"})
	body := get(t, server.NewLocalhostRouter(deps), "/setup").Body.String()
	for _, moved := range []string{"123456", "/judges/pin", `href="/screen/"`, "Big screen on another device", "<svg"} {
		if strings.Contains(body, moved) {
			t.Errorf("the setup still holds %q:\n%s", moved, body)
		}
	}
}

func assertContains(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
}
