package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func TestEveryOrganizerPageHasTheSameHeaderWithItsViewCurrent(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)
	for _, page := range []struct{ path, current string }{
		{"/", `<a href="/" aria-current="page">Rounds</a>`},
		{"/judges", `<a href="/judges" aria-current="page">Judges and devices</a>`},
		{"/judges/tunnel", `<a href="/judges" aria-current="page">Judges and devices</a>`},
		{"/log", `<a href="/log" aria-current="page">Log</a>`},
		{"/setup", `<a href="/setup" aria-current="page">Setup</a>`},
		{"/setup/badges", `<a href="/setup" aria-current="page">Setup</a>`},
	} {
		t.Run(page.path, func(t *testing.T) {
			res := get(t, router, page.path)
			assertPage(t, res, http.StatusOK, `<header class="app-header`, page.current, `title="Puzzle day"`, `<span class="contest-button-name">Puzzle day</span>`,
				`href="/"`, `href="/judges"`, `href="/log"`, `href="/setup"`, `id="app-status"`, `hreflang="fr"`,
				`<footer class="app-footer no-print">Puzzle contest timer `+apptest.Version+`</footer>`)
			header := between(res.Body.String(), `<header class="app-header`, `</header>`)
			for _, action := range []string{`/screen/`, `/badges`, "Set up the tunnel"} {
				if strings.Contains(header, action) {
					t.Errorf("the header holds the action %q:\n%s", action, header)
				}
			}
			if strings.Count(header, `aria-current="page"`) != 1 {
				t.Errorf("not exactly one current view:\n%s", header)
			}
		})
	}
}

func TestHeaderStatusLeadsToWhereEachThingIsHandled(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/header/status"), http.StatusOK,
		`href="/#todo" title="To do: 1"`, `href="/judges#tunnel" title="No tunnel"`, `status-alert`, `href="/judges#judges" title="Clocks in sync"`)
	if got := get(t, router, "/header/status"); strings.Contains(got.Body.String(), "<html") {
		t.Error("the fragment has a layout")
	}

	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), ClockGapMS: -61_000, Judge: "j1"},
	)
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, `href="/#todo" title="To do: 2"`, `href="/judges#judge-j1" title="Clock off: Judith"`)
	assertPage(t, get(t, router, "/judges"), http.StatusOK, `<tr id="judge-j1">`, `id="judges"`, `id="tunnel"`)
	assertPage(t, get(t, router, "/"), http.StatusOK, `id="todo"`)

	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Jules", TokenHash: "h2"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(20 * time.Minute), ClockGapMS: 62_000, Judge: "j2"},
	)
	assertPage(t, get(t, router, "/header/status?lang=fr"), http.StatusOK, `href="/judges#judges" title="2 horloges décalées"`, "À faire : 2", "Sans tunnel")
}

func TestHeaderTunnelSlotIsGreyWithoutTheTunnelAndShowsItsStateWithIt(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	unused := `<a class="status-slot status-tunnel status-calm" href="/judges#tunnel" title="No tunnel">No tunnel</a>`
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, unused)
	assertPage(t, get(t, router, "/header/status?lang=fr"), http.StatusOK,
		`<a class="status-slot status-tunnel status-calm" href="/judges#tunnel" title="Sans tunnel">Sans tunnel</a>`)
	for _, tc := range []struct {
		state tunnel.State
		want  string
	}{
		{tunnel.State{Status: tunnel.Up}, `<a class="status-slot status-tunnel status-fine" href="/judges#tunnel" title="Tunnel: up">`},
		{tunnel.State{Status: tunnel.Reconnecting}, `<a class="status-slot status-tunnel status-warn" href="/judges#tunnel" title="Tunnel: reconnecting">`},
		{tunnel.State{Status: tunnel.Off}, `<a class="status-slot status-tunnel status-alert" href="/judges#tunnel" title="Tunnel: off">`},
	} {
		deps.Tunnel.Runner.Start(newFake(t, tc.state))
		assertPage(t, get(t, router, "/header/status"), http.StatusOK, tc.want)
	}
	deps.Tunnel.Runner.Stop()
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, unused)
}

func between(text, from, to string) string {
	_, after, _ := strings.Cut(text, from)
	inside, _, _ := strings.Cut(after, to)
	return inside
}
