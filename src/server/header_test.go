package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func TestEveryOrganizerPageHasTheSameHeaderWithItsViewCurrent(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)
	for _, page := range []struct{ path, current string }{
		{"/", `<a href="/" aria-current="page">Rounds</a>`},
		{"/live", `<a href="/live#judges" aria-current="page">Judges and devices</a>`},
		{"/tunnel-setup", `<a href="/live#judges" aria-current="page">Judges and devices</a>`},
		{"/log", `<a href="/log" aria-current="page">Log</a>`},
		{"/history/item/f1", `<a href="/log" aria-current="page">Log</a>`},
		{"/history/team/1", `<a href="/log" aria-current="page">Log</a>`},
		{"/setup", `<a href="/setup" aria-current="page">Setup</a>`},
		{"/badges", `<a href="/setup" aria-current="page">Setup</a>`},
	} {
		t.Run(page.path, func(t *testing.T) {
			res := get(t, router, page.path)
			assertPage(t, res, http.StatusOK, `<header class="app-header`, page.current, `title="Puzzle day, 2026-12-20">Puzzle day</div>`,
				`href="/"`, `href="/live#judges"`, `href="/log"`, `href="/setup"`, `id="app-status"`, `hreflang="fr"`)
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
		`href="/#todo" title="To do: 1"`, `href="/tunnel-setup" title="Tunnel: off"`, `status-alert`, `href="/live#judges" title="Clocks in sync"`)
	if got := get(t, router, "/header/status"); strings.Contains(got.Body.String(), "<html") {
		t.Error("the fragment has a layout")
	}

	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), ClockGapMS: -1500, Judge: "j1"},
	)
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, `href="/#todo" title="To do: 2"`, `href="/live#judge-j1" title="Clock off: Judith"`)
	assertPage(t, get(t, router, "/live"), http.StatusOK, `<tr id="judge-j1">`, `id="judges"`)
	assertPage(t, get(t, router, "/"), http.StatusOK, `id="todo"`)

	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Jules", TokenHash: "h2"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(20 * time.Minute), ClockGapMS: 2000, Judge: "j2"},
	)
	assertPage(t, get(t, router, "/header/status?lang=fr"), http.StatusOK, `href="/live#judges" title="2 horloges décalées"`, "À faire : 2", "Tunnel : inactif")
}

func between(text, from, to string) string {
	_, after, _ := strings.Cut(text, from)
	inside, _, _ := strings.Cut(after, to)
	return inside
}
