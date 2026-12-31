package server_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// screenKeyOf is the key the open contest got when it was made.
func screenKeyOf(deps server.Deps) string { return deps.Contests.Current().State().ScreenKey }

// runningContest has Solo started with team 1 finished in 0:12:34, team 2 counted at 312 pieces and team 3 with
// nothing yet; Duo is not started.
func runningContest(t *testing.T, deps server.Deps) {
	t.Helper()
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 2, "r1", "Paul")
	addTeam(t, deps, 3, "r1", "Zoé")
	addTeam(t, deps, 4, "r2", "Duo team")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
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
			assertPage(t, get(t, router, "/screen/"), http.StatusOK, `data-refresh-ms="2000"`, `data-refresh-url="/screen/ranking?lang=en"`, "/static/refresh.js", "Solo")
			assertPage(t, get(t, router, "/screen/ranking?rankings=1"), http.StatusOK, "Solo", "Anna")
		})
	}
}

func TestTunnelBigScreenNeedsTheScreenKey(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	screenKey := screenKeyOf(deps)
	router := server.NewTunnelRouter(deps)
	for _, path := range []string{"/screen/", "/screen/ranking"} {
		for _, query := range []string{"?rankings=1", "?rankings=1&key=", "?rankings=1&key=wrong", "?rankings=1&key=" + strings.ToUpper(screenKey)} {
			res := get(t, router, path+query)
			assertPage(t, res, http.StatusForbidden, "This big screen link is not valid.")
			if strings.Contains(res.Body.String(), "Anna") {
				t.Errorf("%s%s shows the ranking", path, query)
			}
		}
	}
	assertPage(t, get(t, router, "/screen/?key=wrong", "Accept-Language", "fr"), http.StatusForbidden, "Ce lien vers le grand écran n&#39;est pas valable.")

	query := url.Values{"key": {screenKey}, "lang": {"en"}, "rankings": {"1"}}.Encode()
	assertPage(t, get(t, router, "/screen/?rankings=1&key="+screenKey), http.StatusOK,
		`data-refresh-ms="10000"`, `data-refresh-url="/screen/ranking?`+strings.ReplaceAll(query, "&", "&amp;")+`"`, "Anna")
	assertPage(t, get(t, router, "/screen/ranking?rankings=1&key="+screenKey), http.StatusOK, "Anna")
}

func TestScreenKeyIsRandomPerContestAndUnlikeAPIN(t *testing.T) {
	var keys []string
	for range 2 {
		deps := newDeps(t)
		post(t, server.NewLocalhostRouter(deps), "/setup/contest", url.Values{"name": {"Puzzle day"}})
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
	assertPage(t, get(t, router, "/screen/"), http.StatusOK, "Puzzle day", "The time left will appear here as soon as the contest starts.")

	runningContest(t, deps)
	res := get(t, router, "/screen/ranking?rankings=1")
	assertPage(t, res, http.StatusOK, "Solo", "0:12:34", "Anna", "312 pieces", "Paul", "data-limit-end-ms=", "data-laptop-now-ms=")
	page := res.Body.String()
	for _, absent := range []string{`>Duo</h2>`, "Duo team", "Zoé", "<html", "flag", "/judge", "<svg"} {
		if strings.Contains(page, absent) {
			t.Errorf("ranking fragment has %q:\n%s", absent, page)
		}
	}
	if strings.Index(page, "Anna") > strings.Index(page, "Paul") {
		t.Errorf("the finisher is not ranked before the counted team:\n%s", page)
	}
}

func TestBigScreenShowsTheRoundsAndThePickerInTheSetupsOrder(t *testing.T) {
	deps := newDeps(t)
	names := []string{"Over 1", "Running 1", "Over 2", "Running 2"}
	setup := contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}}
	for _, name := range names {
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{ID: name, Name: name, PieceTotal: 500, TimeLimitSeconds: 5400})
	}
	apptest.SetSetup(t, deps, setup)
	for _, name := range names {
		startedAt := time.Now().Add(-time.Hour)
		if strings.HasPrefix(name, "Over") {
			startedAt = time.Now().Add(-2 * time.Hour)
		}
		record(t, deps, contest.RoundStarted{RoundID: name}, contest.RoundStartCorrected{RoundID: name, StartedAt: startedAt})
	}
	page := get(t, server.NewLocalhostRouter(deps), "/screen/ranking").Body.String()

	inOrder := func(text string, pattern *regexp.Regexp) string {
		var found []string
		for _, match := range pattern.FindAllStringSubmatch(text, -1) {
			found = append(found, match[1])
		}
		return strings.Join(found, ", ")
	}
	if got := inOrder(page, regexp.MustCompile(`>([^<]+)</h2>`)); got != "Over 1, Running 1, Over 2, Running 2" {
		t.Errorf("rounds shown: %s", got)
	}
	if got := inOrder(between(page, "<nav", "</nav>"), regexp.MustCompile(`>([^<]+)</a>`)); got != "All, Over 1, Running 1, Over 2, Running 2, Rankings of running rounds" {
		t.Errorf("picker: %s", got)
	}
}

// stripOf is the strip's choices as "[x] name -> address", "[ ]" when off, one per line.
func stripOf(page string) string {
	var lines []string
	for _, link := range regexp.MustCompile(`<a href="(.*?)"[^>]*?( aria-current="true")?>([^<]+)</a>`).FindAllStringSubmatch(between(page, "<nav", "</nav>"), -1) {
		box := "[ ]"
		if link[2] != "" {
			box = "[x]"
		}
		lines = append(lines, box+" "+link[3]+" -> "+strings.ReplaceAll(link[1], "&amp;", "&"))
	}
	return strings.Join(lines, "\n")
}

func roundsShown(page string) string {
	var names []string
	for _, match := range regexp.MustCompile(`>([^<]+)</h2>`).FindAllStringSubmatch(page, -1) {
		names = append(names, match[1])
	}
	return strings.Join(names, ", ")
}

func TestBigScreenShowsTheRoundsPickedStartedOrNot(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	for _, c := range []struct{ name, query, shown, strip string }{
		{"by default", "", "Solo", `[x] All -> /screen/?lang=en
[ ] Solo -> /screen/?lang=en&round=r1
[ ] Duo -> /screen/?lang=en&round=r2
[ ] Rankings of running rounds -> /screen/?lang=en&rankings=1`},
		{"one round, not started", "?round=r2", "Duo", `[ ] All -> /screen/?lang=en
[ ] Solo -> /screen/?lang=en&round=r2&round=r1
[x] Duo -> /screen/?lang=en
[ ] Rankings of running rounds -> /screen/?lang=en&rankings=1&round=r2`},
		{"two rounds and the rankings", "?round=r2&round=r1&rankings=1", "Solo, Duo", `[ ] All -> /screen/?lang=en&rankings=1
[x] Solo -> /screen/?lang=en&rankings=1&round=r2
[x] Duo -> /screen/?lang=en&rankings=1&round=r1
[x] Rankings of running rounds -> /screen/?lang=en&round=r1&round=r2`},
		{"a deleted round and another", "?round=deleted&round=r2", "Duo", `[ ] All -> /screen/?lang=en
[ ] Solo -> /screen/?lang=en&round=r2&round=r1
[x] Duo -> /screen/?lang=en
[ ] Rankings of running rounds -> /screen/?lang=en&rankings=1&round=r2`},
		{"a deleted round only", "?round=deleted", "Solo", `[x] All -> /screen/?lang=en
[ ] Solo -> /screen/?lang=en&round=r1
[ ] Duo -> /screen/?lang=en&round=r2
[ ] Rankings of running rounds -> /screen/?lang=en&rankings=1`},
	} {
		t.Run(c.name, func(t *testing.T) {
			page := get(t, router, "/screen/ranking"+c.query).Body.String()
			if got := roundsShown(page); got != c.shown {
				t.Errorf("rounds shown: %s, want %s", got, c.shown)
			}
			if got := stripOf(page); got != c.strip {
				t.Errorf("strip:\n%s\nwant:\n%s", got, c.strip)
			}
		})
	}
	assertPage(t, get(t, router, "/screen/?round=r2&round=r1&rankings=1", "Accept-Language", "fr"), http.StatusOK,
		`data-refresh-url="/screen/ranking?lang=fr&amp;rankings=1&amp;round=r2&amp;round=r1"`, "Pas encore commencée.", "Toutes", "Classements des manches en cours")
}

func TestOnlyTheChoiceOfAllFollowsARoundStartedLater(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	if got := roundsShown(get(t, router, "/screen/ranking").Body.String()); got != "Solo, Duo" {
		t.Errorf("all shows %s", got)
	}
	if got := roundsShown(get(t, router, "/screen/ranking?round=r1").Body.String()); got != "Solo" {
		t.Errorf("Solo alone shows %s", got)
	}
}

func TestBigScreenChoicesKeepTheTunnelKey(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	key := url.QueryEscape(screenKeyOf(deps))
	strip := stripOf(get(t, server.NewTunnelRouter(deps), "/screen/ranking?round=r1&key="+key).Body.String())
	for _, line := range strings.Split(strip, "\n") {
		if !strings.Contains(line, "/screen/?key="+key+"&lang=en") {
			t.Errorf("no key in %s", line)
		}
	}
	if !strings.Contains(strip, "&round=r1&round=r2") {
		t.Errorf("strip:\n%s", strip)
	}
}

func TestBigScreenOffersOnlyTheRankingsWithASingleRound(t *testing.T) {
	deps := newDeps(t)
	apptest.SetSetup(t, deps, contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day"},
		Rounds:  []contest.RoundSetup{{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400}},
	})
	if got := stripOf(get(t, server.NewLocalhostRouter(deps), "/screen/ranking").Body.String()); got != "[ ] Rankings of running rounds -> /screen/?lang=en&rankings=1" {
		t.Errorf("strip:\n%s", got)
	}
}

func TestBigScreenCountsDownThenShowsTheRankingOnceTheTimeLimitIsReached(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	start := now
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)

	for _, c := range []struct {
		elapsed time.Duration
		want    string
	}{
		{-time.Minute, "1:30:00"},
		{0, "1:30:00"},
		{time.Millisecond, "1:30:00"},
		{time.Second, "1:29:59"},
		{time.Hour, "0:30:00"},
		{90*time.Minute - time.Millisecond, "0:00:01"},
	} {
		now = start.Add(c.elapsed)
		page := get(t, router, "/screen/ranking").Body.String()
		if !strings.Contains(page, ">"+c.want+"</p>") || strings.Contains(page, "Anna") {
			t.Errorf("after %s: want %s and no ranking:\n%s", c.elapsed, c.want, page)
		}
	}

	now = start.Add(90 * time.Minute)
	res := get(t, router, "/screen/ranking", "Accept-Language", "fr")
	assertPage(t, res, http.StatusOK, ">Terminée</p>", "Anna", "0:10:00")
	if strings.Contains(res.Body.String(), `class="clock"`) {
		t.Error("a round over still has a countdown")
	}
}

func TestBigScreenHasOneClockForRoundsWithTheSameStartAndTimeLimit(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	apptest.SetSetup(t, deps, contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}, Rounds: []contest.RoundSetup{
		{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
		{ID: "r2", Name: "Kids", PieceTotal: 100, TimeLimitSeconds: 3600},
		{ID: "r3", Name: "Pairs", PieceTotal: 500, TimeLimitSeconds: 5400},
		{ID: "r4", Name: "Later", PieceTotal: 500, TimeLimitSeconds: 5400},
		{ID: "r5", Name: "Never", PieceTotal: 500, TimeLimitSeconds: 5400},
	}})
	router := server.NewLocalhostRouter(deps)
	start := now
	if _, err := deps.Contests.Current().StartRounds([]contest.RoundShown{{ID: "r1"}, {ID: "r2"}, {ID: "r3"}}); err != nil {
		t.Fatal(err)
	}
	now = start.Add(10 * time.Minute)
	record(t, deps, contest.RoundStarted{RoundID: "r4"})
	cards := func(query string) string {
		page := get(t, router, "/screen/ranking"+query).Body.String()
		var found []string
		for _, card := range strings.Split(page, `<section class="screen-card`)[1:] {
			card, _, _ = strings.Cut(card, "</section>")
			text := regexp.MustCompile(`<p class="(?:clock|screen-card-text|screen-over)"[^>]*>([^<]+)</p>`).FindStringSubmatch(card)
			if text == nil {
				t.Fatalf("no time in the card %s", card)
			}
			found = append(found, roundsShown(card)+": "+text[1])
		}
		return strings.Join(found, "; ")
	}
	check := func(when, query, want string) {
		t.Helper()
		if got := cards(query); got != want {
			t.Errorf("%s: %s, want %s", when, got, want)
		}
	}

	check("running", "", "Solo, Pairs: 1:20:00; Kids: 0:50:00; Later: 1:30:00")
	check("with the rankings", "?rankings=1", "Solo, Pairs: 1:20:00; Kids: 0:50:00; Later: 1:30:00")
	check("rounds picked", "?round=r3&round=r4", "Pairs: 1:20:00; Later: 1:30:00")
	check("a round not started", "?round=r1&round=r3&round=r5", "Solo, Pairs: 1:20:00; Never: Not started yet.")
	record(t, deps, contest.RoundStartCorrected{RoundID: "r3", StartedAt: start.Add(time.Minute)})
	check("a start corrected", "", "Solo: 1:20:00; Kids: 0:50:00; Pairs: 1:21:00; Later: 1:30:00")
	record(t, deps, contest.RoundStartCorrected{RoundID: "r3", StartedAt: start})
	now = start.Add(90 * time.Minute)
	check("at the time limit", "", "Solo: Over; Kids: Over; Pairs: Over; Later: 0:10:00")
}

func TestBigScreenSaysWhenARoundHasNoResult(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/screen/ranking?rankings=1"), http.StatusOK, "No finish yet.", `class="clock"`)
	record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-2 * time.Hour)})
	assertPage(t, get(t, router, "/screen/ranking"), http.StatusOK, "No result.", ">Over</p>")
}

func TestJudgesViewGivesTheBigScreenLinksWithQRCodes(t *testing.T) {
	deps := newDeps(t)
	deps.TunnelURL = func() string { return "https://example.ngrok.app" }
	deps.Tunnel.Runner.Start(newFake(t, tunnel.State{Status: tunnel.Up}))
	runningContest(t, deps)
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/judges"), http.StatusOK,
		"Big screen on another device", `href="/screen/"`,
		`<a href="https://example.ngrok.app/screen/?key=`+screenKeyOf(deps)+`">`, `<svg class="qr"`)
}

func TestJudgesViewHasNoTunnelScreenLinkWhileNoTunnelIsKnown(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	res := get(t, server.NewLocalhostRouter(deps), "/judges", "Accept-Language", "fr")
	assertPage(t, res, http.StatusOK, "Grand écran sur un autre appareil")
	if strings.Contains(res.Body.String(), screenKeyOf(deps)) {
		t.Errorf("the judges view shows the screen key without a tunnel:\n%s", pageInfo(t, res.Body))
	}
}
