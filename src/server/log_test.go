package server_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// historyContest logs, in order: setup events, then report f1 (number 81 corrected to 18, then 2, and its time), f2
// (discarded, then cancelled by the judge) and the count c1 of team 3. Teams 1 to 3 are in r1, team 4 in r2.
func historyContest(t *testing.T, deps server.Deps) {
	t.Helper()
	start := liveContest(t, deps)
	minute := time.Minute
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Jade", TokenHash: "h1"},
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Jules", TokenHash: "h2"},
		contest.FinishRecorded{FinishID: "f1", Number: 81, TapTime: start.Add(40*minute + 13*time.Second), Judge: "j1"},
		contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 18, Note: "typo"},
		contest.FinishNumberCorrected{ID: "n2", FinishID: "f1", Corrects: "n1", Number: 2, Note: "really"},
		contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "n2", Time: start.Add(40*minute + 10*time.Second)},
		contest.FinishRecorded{FinishID: "f2", Number: 1, TapTime: start.Add(30 * minute), Judge: "j2"},
		contest.FinishDiscarded{FinishID: "f2", Note: "wrong"},
		contest.FinishCancelled{ID: "x2", FinishID: "f2", Judge: "j2"},
		contest.CountRecorded{ID: "c1", Number: 3, Pieces: 100, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(50 * minute)},
	)
}

func eventIndex(t *testing.T, deps server.Deps, match func(contest.Payload) bool) int {
	t.Helper()
	for i, e := range deps.Contests.Current().Events() {
		if match(e.Payload) {
			return i
		}
	}
	t.Fatal("no such event")
	return -1
}

func rowCount(t *testing.T, router http.Handler, path string) int {
	t.Helper()
	res := get(t, router, path)
	assertPage(t, res, http.StatusOK)
	return strings.Count(res.Body.String(), `class="log-pick"`)
}

func TestEachRoundTabListsItsEventsNewestFirstAndTheLastTabWhatHasNoRound(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	r1, r2, none := rowCount(t, router, "/log?round=r1"), rowCount(t, router, "/log?round=r2"), rowCount(t, router, "/log?round=none")
	if total := len(deps.Contests.Current().Events()); r1+r2+none != total {
		t.Errorf("tabs hold %d + %d + %d events, the log %d", r1, r2, none, total)
	}
	if r1 != 10 || r2 != 0 || none < 2 {
		t.Errorf("r1 %d, r2 %d, none %d", r1, r2, none)
	}
	body := get(t, router, "/log?round=r1").Body.String()
	if newest, oldest := strings.Index(body, "event=13&amp;"), strings.Index(body, "event=2&amp;"); newest < 0 || oldest < 0 || newest > oldest {
		t.Errorf("the newest event is not first (at %d, the oldest at %d)", newest, oldest)
	}
	assertPage(t, get(t, router, "/log?round=none"), http.StatusOK, "Jade", "Judge signed in", "No round")
	if got := rowCount(t, router, "/log"); got != r1 {
		t.Errorf("the default tab has %d events, want the first round's %d", got, r1)
	}
	assertPage(t, get(t, router, "/log?lang=fr"), http.StatusOK, "Journal", "Sans manche", "Heure de l&#39;ordinateur")
}

func TestFiltersApplyAloneAndTogetherWithinATab(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	cases := map[string]int{
		"?round=r1&only=2":                         4,
		"?round=r1&sender=j2":                      2,
		"?round=r1&sender=organizer":               6,
		"?round=r1&kind=finish_recorded":           2,
		"?round=r1&only=2&kind=finish_recorded":    1,
		"?round=r1&sender=j1&kind=finish_recorded": 1,
		"?round=r1&only=1&sender=j2":               2,
		"?round=r1&only=99":                        0,
		"?round=r1&only=abc":                       0,
	}
	for query, want := range cases {
		if got := rowCount(t, router, "/log"+query); got != want {
			t.Errorf("%s: %d rows, want %d", query, got, want)
		}
	}
	assertPage(t, get(t, router, "/log?round=r1&only=99"), http.StatusOK, "No event matches")
}

func TestAnEventShowsItsReportHistoryAndItsTeam(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	isFinish := func(id string) func(contest.Payload) bool {
		return func(p contest.Payload) bool { r, ok := p.(contest.FinishRecorded); return ok && r.FinishID == id }
	}

	f1 := strconv.Itoa(eventIndex(t, deps, isFinish("f1")))
	res := get(t, router, "/log?round=r1&event="+f1)
	assertPage(t, res, http.StatusOK, "History of: Finish, number 2", "number 81 → 18", "number 18 → 2", "typo", "really", "Team 2, Paul", "Raw JSON")
	if strings.Count(res.Body.String(), ">no effect<") != 1 || strings.Count(res.Body.String(), ">current<") != 2 {
		t.Errorf("want 1 no effect and 2 current:\n%s", pageInfo(t, res.Body))
	}
	if strings.Contains(res.Body.String(), "Restore this") {
		t.Error("Restore offered for a finish that is not discarded")
	}

	f2 := strconv.Itoa(eventIndex(t, deps, isFinish("f2")))
	res = get(t, router, "/log?round=r1&event="+f2)
	assertPage(t, res, http.StatusOK, "discarded", "cancelled", "Jules", "Cancelled by its judge: not counted.", "Team 1, Anna")
	if strings.Contains(res.Body.String(), `action="/reports/f2/`) {
		t.Error("a finish its judge cancelled offers corrections, which would change nothing")
	}

	count := strconv.Itoa(eventIndex(t, deps, func(p contest.Payload) bool { _, ok := p.(contest.CountRecorded); return ok }))
	assertPage(t, get(t, router, "/log?round=r1&event="+count), http.StatusOK, "History of: Count, number 3", "100 pieces placed")
	assertPage(t, get(t, router, "/log?round=r1&event=999"), http.StatusOK, "Tap an event")
	assertPage(t, get(t, router, "/log?round=r1&event="+f1+"&lang=fr"), http.StatusOK, "Historique : Arrivée, numéro 2", "sans effet", "en vigueur")
}

func TestTheNumberFilterOpensTheTabHoldingThatNumber(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f3", Number: 77, TapTime: time.Now(), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, get(t, router, "/log?round=r2&only=2&kind=finish_recorded&back=/"), "/log?back=%2F&kind=finish_recorded&only=2&round=r1")
	assertRedirect(t, get(t, router, "/log?round=r1&only=4"), "/log?only=4&round=r2")
	assertRedirect(t, get(t, router, "/log?round=r1&only=77"), "/log?only=77&round=none")
	assertRedirect(t, get(t, router, "/log?round=none&only=81"), "/log?only=81&round=r1")
	for query, want := range map[string]int{"?round=r1&only=81": 4, "?round=r2&only=99": 0, "?round=none&only=77": 1} {
		if got := rowCount(t, router, "/log"+query); got != want {
			t.Errorf("%s: %d rows, want %d", query, got, want)
		}
	}
}

func TestANumberLinkOpensItsRoundsTabWithThatTeamsEventsMarked(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	res := get(t, router, "/log?number=2")
	assertPage(t, res, http.StatusOK, `aria-current="page">Solo`, "Team 2, Paul", "Finish, number 2")
	body := res.Body.String()
	if got := strings.Count(body, `class="marked"`); got != 4 {
		t.Errorf("%d marked rows, want the 4 events of number 2", got)
	}
	if got := rowCount(t, router, "/log?number=2"); got != 10 {
		t.Errorf("%d rows: marking must not filter", got)
	}
	if !strings.Contains(body, `<a href="/log?number=2&amp;round=r1">2</a>`) {
		t.Errorf("the number cells do not link to the team's tab:\n%s", pageInfo(t, body))
	}
	withBack := get(t, router, "/log?number=2&back=/%23flags").Body.String()
	if !strings.Contains(withBack, `<a href="/log?back=%2F%23flags&amp;number=2&amp;round=r1">2</a>`) {
		t.Errorf("a number tapped in the log must keep the back target:\n%s", withBack)
	}
	assertPage(t, get(t, router, "/log?number=77"), http.StatusOK, `aria-current="page">No round`, "No team has this number.")
}

func TestBackLinksOnlyToALocalPath(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertPage(t, get(t, router, "/log?back=/%23flags"), http.StatusOK, `class="log-back"`, `href="/#flags"`, "‹ Back")
	assertPage(t, get(t, router, "/log?back=/&lang=fr"), http.StatusOK, "‹ Retour")
	for _, back := range []string{"//evil.example", "/%5Cevil.example", "https://evil.example", "javascript:alert(1)", "evil", "/a%0Ab", ""} {
		res := get(t, router, "/log?back="+back)
		assertPage(t, res, http.StatusOK)
		if strings.Contains(res.Body.String(), "log-back") || strings.Contains(res.Body.String(), `name="back"`) {
			t.Errorf("back=%q was kept:\n%s", back, pageInfo(t, res.Body))
		}
	}

	f2 := eventIndex(t, deps, func(p contest.Payload) bool { r, ok := p.(contest.FinishRecorded); return ok && r.FinishID == "f2" })
	logURL := "/log?event=" + strconv.Itoa(f2) + "&round=r1"
	res := post(t, router, "/reports/f2/restore", url.Values{"back": {logURL}})
	assertRedirect(t, res, logURL)
	for _, back := range []string{"//evil.example", "https://evil.example", "/\\evil"} {
		assertRedirect(t, post(t, router, "/reports/f2/restore", url.Values{"back": {back}}), "/")
	}
}

func TestLiveRedirectsToTheRoundsView(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	res := get(t, server.NewLocalhostRouter(deps), "/live")
	if res.Code != http.StatusFound || res.Header().Get("Location") != "/" {
		t.Errorf("/live: %d to %q, want 302 to /", res.Code, res.Header().Get("Location"))
	}
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/history/item/f1"), http.StatusNotFound)
}

func TestLogIsOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/live", "/history/team/1", "/log"} {
			if res := get(t, router, path); res.Code != http.StatusNotFound {
				t.Errorf("%s answered %d", path, res.Code)
			}
		}
	}
}

func TestKindFilterNamesAnAcceptanceNeutrally(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	record(t, deps, contest.ReportAccepted{ReportID: "c1", Version: "c1"})
	res := get(t, server.NewLocalhostRouter(deps), "/log?lang=en")
	assertPage(t, res, http.StatusOK, `value="item_accepted"`, ">Accepted<")
	if strings.Contains(between(res.Body.String(), `name="kind"`, `</select>`), "Finish accepted") {
		t.Errorf("the filter names an acceptance as a finish:\n%s", pageInfo(t, res.Body))
	}
}

func TestTheListSaysWhatACorrectionChangedFromAndTo(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertPage(t, get(t, router, "/log?round=r1"), http.StatusOK,
		"number 81 → 18", "number 18 → 2", "time 09:40:13 → 09:40:10")
}

func TestTheDetailPanelCorrectsAnyFinishOrCountFlaggedOrNot(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "plain", Number: 1, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "gone", Number: 2, TapTime: start.Add(45 * time.Minute), Judge: "j1"},
		contest.FinishDiscarded{FinishID: "gone", Note: "wrong team"},
		contest.CountRecorded{ID: "c3", Number: 3, Pieces: 120, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(90 * time.Minute)},
	)
	router := server.NewLocalhostRouter(deps)
	eventOf := func(id string) string {
		return strconv.Itoa(eventIndex(t, deps, func(p contest.Payload) bool { return p.Facts().ReportID == id }))
	}

	res := get(t, router, "/log?round=r1&event="+eventOf("plain"))
	assertPage(t, res, http.StatusOK, "Correct this finish…", "Counts as number 1, finished at 09:40:00.",
		`action="/reports/plain/discard"`, `formaction="/reports/plain/correct-time"`, `formaction="/reports/plain/correct-number"`,
		`name="back" value="/log?event=`+eventOf("plain")+`&amp;round=r1"`)

	res = get(t, router, "/log?round=r1&event="+eventOf("gone"))
	assertPage(t, res, http.StatusOK, "Discarded: not counted.", `action="/reports/gone/restore"`, "Restore this finish")

	res = get(t, router, "/log?round=r1&event="+eventOf("c3"))
	assertPage(t, res, http.StatusOK, "Correct this count…", "Counts for number 3.", `action="/reports/c3/discard"`, `formaction="/add/count"`)

	res = get(t, router, "/log?round=r1&number=1")
	assertPage(t, res, http.StatusOK, "Team 1, Anna", `action="/reports/plain/discard"`)
}

func TestATeamWithoutAResultIsOfferedAFinishOrACountToAdd(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(45 * time.Minute), Judge: "j1"},
		contest.FinishDiscarded{FinishID: "f2"},
	)
	router := server.NewLocalhostRouter(deps)

	res := get(t, router, "/log?round=r1&only=3")
	assertPage(t, res, http.StatusOK, "No event for team 3 yet.", "Team 3, Zoé", "Add a finish…", "Add a count…",
		`<input type="hidden" name="number" value="3">`)
	assertPage(t, get(t, router, "/log?round=r1&only=2"), http.StatusOK, "Add a finish…", "Restore this finish")
	if res := get(t, router, "/log?round=r1&only=1"); strings.Contains(res.Body.String(), "Add a finish…") {
		t.Error("a team with a result is offered a finish to add, not a correction of its own")
	}
	if res := get(t, router, "/log?round=r1&only=99"); strings.Contains(res.Body.String(), "Add a finish…") {
		t.Error("a number of no team is offered a finish to add")
	}
	assertPage(t, get(t, router, "/log?round=r1&number=1&only=3"), http.StatusOK, "Team 3, Zoé")
	assertPage(t, get(t, router, "/log?round=r1&only=3&lang=fr"), http.StatusOK, "Aucun événement pour l&#39;équipe 3 pour l&#39;instant.", "Ajouter une arrivée…")
}

// correctedTwice is f1 of number 81 corrected to 18, then to 2, then its time.
func correctedTwice(start time.Time) []contest.Payload {
	return []contest.Payload{
		contest.FinishRecorded{FinishID: "f1", Number: 81, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 18},
		contest.FinishNumberCorrected{ID: "n2", FinishID: "f1", Corrects: "n1", Number: 2},
		contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "n2", Time: start.Add(30 * time.Minute)},
	}
}

// assertChanges checks the before and after of each correction of correctedTwice, and that they stand in this order.
func assertChanges(t *testing.T, page, class string, inOrder ...string) {
	t.Helper()
	table := between(page, `class="`+class+`"`, "</table>")
	last := -1
	for _, change := range inOrder {
		i := strings.Index(table, change)
		if i < 0 {
			t.Errorf("%q is not in the table:\n%s", change, pageInfo(t, table))
		} else if i < last {
			t.Errorf("%q is not in laptop-time order", change)
		}
		last = i
	}
}

func TestCorrectionsMadeWhileTheLaptopClockMovedBackSayTheValuesTheyReplaced(t *testing.T) {
	clock := time.Now()
	deps := apptest.NewDepsAt(t, func() time.Time { return clock })
	start := liveContest(t, deps)
	clock = clock.Add(time.Hour)
	for i, p := range correctedTwice(start) {
		if i > 1 {
			clock = clock.Add(-time.Minute)
		} else {
			clock = clock.Add(10 * time.Minute)
		}
		record(t, deps, p)
	}
	f1 := eventIndex(t, deps, func(p contest.Payload) bool { return p.Kind() == "finish_recorded" })
	page := get(t, server.NewLocalhostRouter(deps), "/log?round=r1&event="+strconv.Itoa(f1)).Body.String()

	t.Run("list", func(t *testing.T) {
		assertChanges(t, page, "log-table", "number 81 → 18", "number 18 → 2", "time 09:40:00 → 09:30:00")
	})
	t.Run("detail", func(t *testing.T) {
		assertChanges(t, page, "history-table", "time 09:40:00 → 09:30:00", "number 18 → 2", "number 81 → 18")
	})
}

func TestCorrectionsSayTheValuesTheyReplacedWhateverTheirPositionInTheLog(t *testing.T) {
	dir := t.TempDir()
	deps := apptest.NewDepsIn(t, dir)
	record(t, deps, correctedTwice(liveContest(t, deps))...)
	files, err := filepath.Glob(filepath.Join(dir, "contests", "*", "events.jsonl"))
	if err != nil || len(files) != 1 {
		t.Fatalf("logs %v, %v", files, err)
	}
	log, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	slices.Reverse(lines)
	if err := os.WriteFile(files[0], []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	reopened := apptest.NewDepsIn(t, dir)
	f1 := eventIndex(t, reopened, func(p contest.Payload) bool { return p.Kind() == "finish_recorded" })
	page := get(t, server.NewLocalhostRouter(reopened), "/log?round=r1&event="+strconv.Itoa(f1)).Body.String()
	t.Run("list", func(t *testing.T) {
		assertChanges(t, page, "log-table", "time 09:40:00 → 09:30:00", "number 18 → 2", "number 81 → 18")
	})
	t.Run("detail", func(t *testing.T) {
		assertChanges(t, page, "history-table", "number 81 → 18", "number 18 → 2", "time 09:40:00 → 09:30:00")
	})
}

func TestAJudgePinIsSentByTheOrganizer(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	atCreation := strings.Count(between(get(t, router, "/log?round=none&sender=organizer&kind=judge_pin_set").Body.String(), "<tbody>", "</tbody>"), `title="Organizer"`)
	record(t, deps, contest.JudgePinSet{Pin: "123456"})
	after := strings.Count(between(get(t, router, "/log?round=none&sender=organizer&kind=judge_pin_set").Body.String(), "<tbody>", "</tbody>"), `title="Organizer"`)
	if atCreation != 1 || after != 2 {
		t.Errorf("%d PINs by the organizer in a new contest, then %d, want 1 then 2", atCreation, after)
	}
}
