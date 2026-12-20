package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func historyContest(t *testing.T, deps server.Deps) {
	t.Helper()
	start := liveContest(t, deps)
	minute := time.Minute
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Jade", TokenHash: "h1"},
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Jules", TokenHash: "h2"},
		contest.FinishRecorded{FinishID: "f1", Number: 81, TapTime: start.Add(40*minute + 13*time.Second), Judge: "j1"},
		contest.FinishNumberCorrected{FinishID: "f1", Number: 18, Note: "typo"},
		contest.FinishNumberCorrected{FinishID: "f1", Number: 2, Note: "really"},
		contest.FinishTimeCorrected{FinishID: "f1", Time: start.Add(40*minute + 10*time.Second)},
		contest.FinishRecorded{FinishID: "f2", Number: 1, TapTime: start.Add(30 * minute), Judge: "j2"},
		contest.FinishDiscarded{FinishID: "f2", Note: "wrong"},
		contest.FinishCancelled{ID: "x2", FinishID: "f2", Judge: "j2"},
		contest.CountRecorded{ID: "c1", Number: 3, Pieces: 100, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(50 * minute)},
	)
}

func TestItemHistoryShowsChangesAndWhichDecisionIsCurrent(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	res := get(t, router, "/history/item/f1")
	assertPage(t, res, http.StatusOK, "Finish, number 2", "Jade", "organizer", "number 81 → 18", "number 18 → 2", "typo", "really", "/history/team/2")
	if !strings.Contains(res.Body.String(), "time ") || !strings.Contains(res.Body.String(), " → ") {
		t.Errorf("no time change:\n%s", res.Body)
	}
	body := res.Body.String()
	if strings.Count(body, ">no effect<") != 1 || strings.Count(body, ">current<") != 2 {
		t.Errorf("want 1 no effect and 2 current:\n%s", body)
	}
	if first, second := strings.Index(body, "81 → 18"), strings.Index(body, "18 → 2"); first > second {
		t.Errorf("entries out of order")
	}

	res = get(t, router, "/history/item/f2")
	assertPage(t, res, http.StatusOK, "discarded", "cancelled", "Jules")
	if strings.Count(res.Body.String(), ">no effect<") != 1 || strings.Contains(res.Body.String(), ">current<") {
		t.Errorf("a discard after a cancel must have no effect:\n%s", res.Body)
	}

	assertPage(t, get(t, router, "/history/item/c1"), http.StatusOK, "Count, number 3", "100 pieces placed")
	assertPage(t, get(t, router, "/history/item/nothing"), http.StatusNotFound)
	assertPage(t, get(t, router, "/history/item/f1", "Accept-Language", "fr"), http.StatusOK, "numéro 81 → 18", "sans effet", "en vigueur")
}

func TestTeamHistoryPicksUpItemsMovedByANumberCorrection(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	res := get(t, router, "/history/team/2")
	assertPage(t, res, http.StatusOK, "Team 2", "Paul", "Finish, number 2", "number 81 → 18", "/history/item/f1", "team 2: Paul", "Solo")
	if strings.Contains(res.Body.String(), "100 pieces") {
		t.Errorf("another team's count shown:\n%s", res.Body)
	}
	res = get(t, router, "/history/team/1")
	assertPage(t, res, http.StatusOK, "/history/item/f2", "cancelled")
	if strings.Contains(res.Body.String(), "/history/item/f1") {
		t.Errorf("finish f1 was never team 1's")
	}
	assertPage(t, get(t, router, "/history/team/81"), http.StatusOK, "/history/item/f1")
	assertPage(t, get(t, router, "/history/team/77"), http.StatusNotFound)
	assertPage(t, get(t, router, "/history/team/abc"), http.StatusNotFound)
}

func TestFullLogFiltersAloneAndCombinedAndShowsRawJSON(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	rows := func(query string) int {
		res := get(t, router, "/log"+query)
		assertPage(t, res, http.StatusOK)
		return strings.Count(res.Body.String(), "<details>")
	}
	total := len(deps.Store.Events())
	if got := rows(""); got != total {
		t.Errorf("%d rows, want %d", got, total)
	}
	cases := map[string]int{
		"?number=2":                      5,
		"?judge=j2":                      3,
		"?judge=organizer":               5,
		"?round=r2":                      2,
		"?kind=finish_recorded":          2,
		"?number=2&kind=finish_recorded": 1,
		"?judge=j1&kind=finish_recorded": 1,
		"?number=1&judge=j2&round=r1":    2,
		"?number=99":                     0,
	}
	for query, want := range cases {
		if got := rows(query); got != want {
			t.Errorf("%s: %d rows, want %d", query, got, want)
		}
	}
	res := get(t, router, "/log?kind=finish_cancelled")
	assertPage(t, res, http.StatusOK, "&#34;kind&#34;: &#34;finish_cancelled&#34;", "&#34;finish_id&#34;: &#34;f2&#34;", "/history/item/f2", "Raw JSON")
	assertPage(t, get(t, router, "/log?number=99"), http.StatusOK, "No event matches")
	assertPage(t, get(t, router, "/log?number=2&lang=fr"), http.StatusOK, "JSON brut", "Journal complet")
}

func TestHistoryViewsAreOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/history/item/f1", "/history/team/1", "/log"} {
			if res := get(t, router, path); res.Code != http.StatusNotFound {
				t.Errorf("%s answered %d", path, res.Code)
			}
		}
	}
}
