package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

const screenKey = "abcdefghijklmnopqrstuvwxyz"

// runningContest has Solo started with team 1 finished in 0:12:34, team 2 counted at 312 pieces and team 3 with
// nothing yet; Duo is not started.
func runningContest(t *testing.T, deps server.Deps) {
	t.Helper()
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 2, "r1", "Paul")
	addTeam(t, deps, 3, "r1", "Zoé")
	addTeam(t, deps, 4, "r2", "Duo team")
	record(t, deps,
		contest.ScreenKeyCreated{Key: screenKey},
		contest.RoundStarted{RoundID: "r1"},
	)
	start := deps.Contests.Current().State().Rounds[0].Start()
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(12*time.Minute + 34*time.Second), Judge: "j1"},
		contest.CountRecorded{ID: "c1", Number: 2, Pieces: 312, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(time.Hour)},
	)
}

func TestBigScreenIsOpenOnTheLaptopAndTheLocalNetworkWithA2sRefresh(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	for name, router := range map[string]http.Handler{
		"localhost":     server.NewLocalhostRouter(deps),
		"local network": server.NewLocalNetworkRouter(deps),
	} {
		t.Run(name, func(t *testing.T) {
			assertPage(t, get(t, router, "/screen/"), http.StatusOK, `data-refresh-ms="2000"`, `data-refresh-url="/screen/ranking?lang=en"`, "/static/refresh.js", "Solo", "Anna")
			assertPage(t, get(t, router, "/screen/ranking"), http.StatusOK, "Solo", "Anna")
		})
	}
}

func TestTunnelBigScreenNeedsTheScreenKey(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	router := server.NewTunnelRouter(deps)
	for _, path := range []string{"/screen/", "/screen/ranking"} {
		for _, query := range []string{"", "?key=", "?key=wrong", "?key=" + strings.ToUpper(screenKey)} {
			res := get(t, router, path+query)
			assertPage(t, res, http.StatusForbidden, "This big screen link is not valid.")
			if strings.Contains(res.Body.String(), "Anna") {
				t.Errorf("%s%s shows the ranking", path, query)
			}
		}
	}
	assertPage(t, get(t, router, "/screen/?key=wrong", "Accept-Language", "fr"), http.StatusForbidden, "Ce lien vers le grand écran n&#39;est pas valable.")

	query := url.Values{"key": {screenKey}, "lang": {"en"}}.Encode()
	assertPage(t, get(t, router, "/screen/?key="+screenKey), http.StatusOK,
		`data-refresh-ms="10000"`, `data-refresh-url="/screen/ranking?`+strings.ReplaceAll(query, "&", "&amp;")+`"`, "Anna")
	assertPage(t, get(t, router, "/screen/ranking?key="+screenKey), http.StatusOK, "Anna")
}

func TestTunnelBigScreenIsRefusedBeforeAKeyExists(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	assertPage(t, get(t, server.NewTunnelRouter(deps), "/screen/?key="), http.StatusForbidden)
}

func TestScreenKeyIsRandomPerContestAndUnlikeAPIN(t *testing.T) {
	var keys []string
	for range 2 {
		deps := newDeps(t)
		post(t, server.NewLocalhostRouter(deps), "/setup/contest", url.Values{"name": {"Puzzle day"}, "date": {"20.12.2026"}})
		keys = append(keys, deps.Contests.Current().State().ScreenKey)
	}
	if keys[0] == keys[1] {
		t.Errorf("two contests got the same screen key %q", keys[0])
	}
	for _, key := range keys {
		if len(key) < 20 || strings.Trim(key, "0123456789") == "" {
			t.Errorf("screen key %q is short or all digits, like a PIN", key)
		}
	}
}

func TestBigScreenShowsStartedRoundsRankedTeamsAndNoFlags(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	setupContest(t, deps)
	assertPage(t, get(t, router, "/screen/"), http.StatusOK, "Puzzle day", "The live ranking will appear here as soon as the contest starts.")

	runningContest(t, deps)
	res := get(t, router, "/screen/ranking")
	assertPage(t, res, http.StatusOK, "Solo", "0:12:34", "Anna", "312 pieces", "Paul", "data-start-ms=", "data-laptop-now-ms=")
	page := res.Body.String()
	for _, absent := range []string{"Duo", "Zoé", "<html", "flag", "/judge", "<svg"} {
		if strings.Contains(page, absent) {
			t.Errorf("ranking fragment has %q:\n%s", absent, page)
		}
	}
	if strings.Index(page, "Anna") > strings.Index(page, "Paul") {
		t.Errorf("the finisher is not ranked before the counted team:\n%s", page)
	}
}

func TestBigScreenClockShowsTheLimitReached(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-2 * time.Hour)})
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/screen/ranking", "Accept-Language", "fr"), http.StatusOK, "Temps limite atteint (1:30:00)")
}

func TestJudgesViewGivesTheBigScreenLinksWithQRCodes(t *testing.T) {
	deps := newDeps(t)
	deps.TunnelURL = func() string { return "https://example.ngrok.app" }
	deps.Tunnel.Runner.Start(newFake(t, tunnel.State{Status: tunnel.Up}))
	runningContest(t, deps)
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges"), http.StatusOK,
		"Big screen on another device", `href="/screen/"`,
		`<a href="https://example.ngrok.app/screen/?key=`+screenKey+`">`, `<svg class="qr"`)
}

func TestJudgesViewHasNoTunnelScreenLinkWhileNoTunnelIsKnown(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	res := get(t, server.NewLocalhostRouter(deps), "/judges", "Accept-Language", "fr")
	assertPage(t, res, http.StatusOK, "Grand écran sur un autre appareil")
	if strings.Contains(res.Body.String(), screenKey) {
		t.Errorf("the judges view shows the screen key without a tunnel:\n%s", pageInfo(t, res.Body))
	}
}
