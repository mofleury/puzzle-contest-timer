package server_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// laptop drives the organizer's views at the smallest supported width.
type laptop struct{ browserPage }

func openLaptop(t *testing.T, deps server.Deps, path, ready string) laptop {
	t.Helper()
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	l := laptop{openPage(t, 1024, 768)}
	l.do(chromedp.Navigate(base+path), chromedp.WaitReady(chromedp.CSS(ready)))
	return l
}

func openRoundsView(t *testing.T, deps server.Deps, path string) laptop {
	t.Helper()
	return openLaptop(t, deps, path, "#todo-body")
}

// waitForRefresh waits until the to-do list has been fetched again at least once.
func (l laptop) waitForRefresh() {
	l.t.Helper()
	l.run(`window.refreshes = 0; document.getElementById("todo-body").addEventListener("refreshed", () => window.refreshes++)`)
	l.waitFor(`window.refreshes >= 1`)
}

func TestRoundsViewStartsARoundOnlyAfterItsConfirmation(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	l := openRoundsView(t, deps, "/")

	l.click(`[data-start-round="r1"]`)
	l.waitFor(`document.getElementById("start-dialog").open`)
	if text := eval[string](l.browserPage, `document.getElementById("start-dialog").innerText`); !strings.Contains(text, "cannot be undone") || !strings.Contains(text, "1 team, 90 min") {
		t.Errorf("the confirmation says %q", text)
	}
	l.click(`#start-dialog button[formmethod="dialog"]`)
	l.waitFor(`!document.getElementById("start-dialog").open`)
	if deps.Contests.Current().State().Rounds[0].Started() {
		t.Fatal("Don't start started the round")
	}

	l.click(`[data-start-round="r1"]`)
	l.click(`#start-dialog button.primary`)
	l.waitFor(`document.querySelector('.round-card[data-round="r1"]')?.classList.contains("stage-running") === true`)
	if !deps.Contests.Current().State().Rounds[0].Started() || deps.Contests.Current().State().Rounds[1].Started() {
		t.Errorf("rounds %+v", deps.Contests.Current().State().Rounds)
	}
	l.waitFor(`document.querySelector('.round-card[data-round="r1"] [data-clock]').textContent !== "0:00:00"`)
}

func TestDecidingAFlagGreysItsLineWithUndoUntilTheNextReload(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "checked with the judge")
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if text := eval[string](l.browserPage, `document.querySelector("#todo-f1 .todo-done").innerText`); !strings.Contains(text, "Accepted") || !strings.Contains(text, "Undo") {
		t.Errorf("the decided line says %q", text)
	}
	if got := lastEvent(deps).Payload; got != (contest.ReportAccepted{ReportID: "f1", Version: "f1", Note: "checked with the judge"}) {
		t.Errorf("logged %#v", got)
	}

	l.waitForRefresh()
	l.waitForRefresh()
	if !eval[bool](l.browserPage, `document.getElementById("todo-f1")?.classList.contains("decided") === true`) {
		t.Fatal("the decided line left at a live refresh")
	}

	l.click(`#todo-f1 [data-undo]`)
	l.waitFor(`!document.getElementById("todo-f1").classList.contains("decided")`)
	if got := lastEvent(deps).Payload; got != (contest.ReportAcceptanceWithdrawn{ReportID: "f1", Version: "f1"}) {
		t.Errorf("Undo logged %#v", got)
	}
	if _, open := openFlags(deps)["f1"]; !open {
		t.Error("the flag is not back after Undo")
	}

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button.danger`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.do(chromedp.Reload(), chromedp.WaitReady(chromedp.CSS("#todo-body")))
	if eval[bool](l.browserPage, `document.getElementById("todo-f1") !== null`) {
		t.Error("the decided line is still there after a reload")
	}
}

func TestARefusedDecisionKeepsWhatWasTypedAndSaysWhyBesideIt(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/?lang=fr")
	before := len(deps.Contests.Current().Events())

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "à vérifier")
	l.typeInto(`#todo-f1 input[name=time]`, "midi")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(`!document.querySelector("#todo-f1 .form-error").hidden`)
	if text := eval[string](l.browserPage, `document.querySelector("#todo-f1 .form-error").innerText`); text != "Saisissez l'heure au format HH:MM:SS." {
		t.Errorf("error %q", text)
	}
	kept := `document.querySelector("#todo-f1 input[name=time]").value === "midi" && document.querySelector("#todo-f1 input[name=note]").value === "à vérifier" && !document.querySelector("#todo-f1 .todo-panel").hidden`
	if !eval[bool](l.browserPage, kept) {
		t.Error("the refused decision lost what was typed or closed its panel")
	}
	if after := len(deps.Contests.Current().Events()); after != before {
		t.Errorf("a refused decision logged %d events", after-before)
	}
}

func TestTheToDoListRefreshesWhileAPanelIsOpenKeepingWhatIsTyped(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "half typed")
	record(t, deps,
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f3", Number: 2, TapTime: start.Add(110 * time.Minute), Judge: "j2"},
	)
	l.waitFor(`document.getElementById("todo-f3") !== null`)
	kept := `document.getElementById("todo-f1").classList.contains("open") && document.querySelector("#todo-f1 input[name=note]").value === "half typed" && document.activeElement === document.querySelector("#todo-f1 input[name=note]")`
	if !eval[bool](l.browserPage, kept) {
		t.Error("the refresh lost the open panel, what was typed or the focus")
	}
	order := eval[string](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].map((li) => li.id).join(" ")`)
	if order != "todo-f1 todo-f3 todo-missing-r1" {
		t.Errorf("lines in order %q", order)
	}
	l.waitFor(`document.querySelector("#app-status .status-todo").textContent === "To do: 3"`)
}

func TestAddingACountToATeamStillToCount(t *testing.T) {
	deps := newFastDeps(t)
	liveContest(t, deps)
	l := openRoundsView(t, deps, "/")
	if text := eval[string](l.browserPage, `document.querySelector("#todo-missing-r1 [data-group-text]").textContent`); text != "Solo: 3 teams still to count" {
		t.Errorf("grouped line %q", text)
	}

	l.click(`#todo-missing-r1 [data-toggle]`)
	l.click(`#todo-team-3 [data-open-form="finish"]`)
	if now := eval[string](l.browserPage, `document.querySelector('#todo-team-3 form[data-form="finish"] input[name=time]').value`); len(now) != 8 || now[2] != ':' {
		t.Errorf("the finish time is not preset to now: %q", now)
	}
	l.click(`#todo-team-2 [data-open-form="count"]`)
	l.typeInto(`#todo-team-2 input[name=pieces]`, "120")
	l.click(`#todo-team-2 form[data-form="count"] button[type=submit]`)
	l.waitFor(`document.getElementById("todo-team-2").classList.contains("decided")`)
	added, ok := lastEvent(deps).Payload.(contest.CountAdded)
	if !ok || added.Number != 2 || added.Pieces != 120 || added.Mode != contest.CountPlaced {
		t.Fatalf("logged %#v", lastEvent(deps).Payload)
	}
	l.waitFor(`document.querySelector("#todo-missing-r1 [data-group-text]").textContent === "Solo: 2 teams still to count"`)
	if !eval[bool](l.browserPage, `document.getElementById("todo-team-2").classList.contains("decided")`) {
		t.Error("the team given a count left at the refresh")
	}

	l.click(`#todo-team-2 [data-undo]`)
	l.waitFor(`!document.getElementById("todo-team-2").classList.contains("decided")`)
	if got := lastEvent(deps).Payload; got != (contest.CountDiscarded{CountID: added.ID}) {
		t.Errorf("Undo logged %#v", got)
	}
}

// TestABigRoundAtItsTimeLimitKeepsTheFlagsInView: 65 teams in Solo, 40 of them with no result at the time limit, while
// two other rounds run, at 1024 px in French.
func TestABigRoundAtItsTimeLimitKeepsTheFlagsInView(t *testing.T) {
	deps := newFastDeps(t)
	apptest.SetSetup(t, deps, contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duos du samedi après-midi, manche de qualification", PieceTotal: 1000, TimeLimitSeconds: 7200},
			{ID: "r3", Name: "Équipes", PieceTotal: 2000, TimeLimitSeconds: 10800},
		},
	})
	if _, err := deps.Contests.Current().ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		for n := 1; n <= 65; n++ {
			setup = contesttest.WithTeam(setup, n, "r1", fmt.Sprintf("Participante au nom assez long numéro %d", n))
		}
		setup = contesttest.WithTeam(setup, 101, "r2", "Duo A")
		return contesttest.WithTeam(setup, 201, "r3", "Équipe A"), nil
	}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	start := now.Add(-2 * time.Hour)
	record(t, deps,
		contest.RoundStarted{RoundID: "r1"}, contest.RoundStartCorrected{RoundID: "r1", StartedAt: start},
		contest.RoundStarted{RoundID: "r2"}, contest.RoundStarted{RoundID: "r3"},
	)
	for n := 1; n <= 20; n++ {
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", n), Number: n, TapTime: start.Add(time.Duration(30+n) * time.Minute), Judge: "j1"})
	}
	for n := 21; n <= 25; n++ {
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("late%d", n), Number: n, TapTime: start.Add(95 * time.Minute), Judge: "j1"})
	}
	record(t, deps,
		contest.FinishRecorded{FinishID: "dup1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j2"},
		contest.FinishRecorded{FinishID: "u1", Number: 999, TapTime: now.Add(-time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "e1", Number: 101, Pieces: 10, Mode: contest.CountPlaced, Judge: "j1", CountedAt: now},
	)
	l := openRoundsView(t, deps, "/?lang=fr#todo")

	lines := eval[string](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].map((li) => li.id).join(" ")`)
	want := "todo-u1 todo-late21 todo-late22 todo-late23 todo-late24 todo-late25 todo-dup1 todo-missing-r1 todo-e1"
	if lines != want {
		t.Errorf("lines\n got %s\nwant %s", lines, want)
	}
	if text := eval[string](l.browserPage, `document.querySelector("#todo-missing-r1 [data-group-text]").textContent`); text != "Solo : 40 équipes encore à compter" {
		t.Errorf("grouped line %q", text)
	}
	if got := eval[string](l.browserPage, `document.querySelector('.round-card[data-round="r1"] .card-todo').textContent`); got != "7 à faire" {
		t.Errorf("Solo's card counts %q", got)
	}
	l.waitFor(`document.querySelector("#app-status .status-todo").textContent === "À faire : 9"`)
	if running := eval[int](l.browserPage, `document.querySelectorAll(".round-card.stage-running").length`); running != 2 {
		t.Errorf("%v running rounds shown", running)
	}

	fits := `(() => {
		const group = document.getElementById("todo-missing-r1").getBoundingClientRect();
		return group.height < 100 && document.documentElement.scrollWidth <= window.innerWidth;
	})()`
	if !eval[bool](l.browserPage, fits) {
		t.Error("the grouped line is not one line, or the page overflows at 1024 px")
	}

	l.click(`[data-filter="r2"]`)
	if shown := eval[string](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).map((li) => li.id).join(" ")`); shown != "todo-e1" {
		t.Errorf("the Duos filter shows %q", shown)
	}
	l.waitForRefresh()
	if shown := eval[int](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).length`); shown != 1 {
		t.Error("the filter did not hold through a refresh")
	}

	l.click(`[data-filter="all"]`)
	l.click(`.round-card[data-round="r2"] .card-todo`)
	if shown := eval[string](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).map((li) => li.id).join(" ")`); shown != "todo-e1" {
		t.Errorf("the Duos card's count shows %q", shown)
	}
	if !eval[bool](l.browserPage, `document.querySelector('[data-filter="r2"]').getAttribute("aria-pressed") === "true"`) {
		t.Error("the Duos filter is not shown as chosen after a tap on its card's count")
	}
	if !eval[bool](l.browserPage, `document.querySelector('.round-card[data-round="r3"] .card-todo').disabled`) {
		t.Error("a card with nothing to do offers its count as a button")
	}

	l.click(`[data-filter="all"]`)
	l.click(`#todo-missing-r1 [data-toggle]`)
	if teams := eval[int](l.browserPage, `document.querySelectorAll("#todo-missing-r1 .todo-team-row").length`); teams != 40 {
		t.Errorf("%v teams unfolded, want 40", teams)
	}
}

func TestRankingPanelOpensFromItsCardAndItsFlagMarkLeadsToTheLine(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`.round-card[data-round="r1"] a[href="#ranking-r1"]`)
	l.waitFor(`getComputedStyle(document.getElementById("ranking-r1")).display !== "none"`)
	l.click(`#ranking-r1 .flag-mark`)
	l.waitFor(`getComputedStyle(document.getElementById("ranking-r1")).display === "none"`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("open")`)
}

const rankingShown = `getComputedStyle(document.getElementById("ranking-r1")).display !== "none"`

func TestEscapeClosesTheRankingPanelAsItsCloseLinkDoes(t *testing.T) {
	deps := newFastDeps(t)
	liveContest(t, deps)
	l := openRoundsView(t, deps, "/")
	openRanking := func() {
		t.Helper()
		l.click(`.round-card[data-round="r1"] a[href="#ranking-r1"]`)
		l.waitFor(rankingShown)
	}

	openRanking()
	pagesVisited := eval[int](l.browserPage, `history.length`)
	l.click(`#ranking-r1 summary`)
	l.typeInto(`#ranking-r1 input[name=note]`, "pressed late")
	l.do(chromedp.KeyEvent(kb.Escape))
	l.waitFor(`!(` + rankingShown + `)`)
	if hash := eval[string](l.browserPage, `location.hash`); hash != "#round-cards" {
		t.Errorf("Escape leads to %q, the Close link to #round-cards", hash)
	}
	if now := eval[int](l.browserPage, `history.length`); now != pagesVisited {
		t.Errorf("Escape made the history go from %d to %d entries", pagesVisited, now)
	}
	if typed := eval[string](l.browserPage, `document.querySelector("#ranking-r1 input[name=note]").value`); typed != "pressed late" {
		t.Errorf("Escape left %q in the note", typed)
	}
	l.run(`document.getElementById("round-cards").addEventListener("refreshed", () => window.cardsRefreshed = true)`)
	l.waitFor(`window.cardsRefreshed === true`)
	l.do(chromedp.KeyEvent(kb.Tab))
	if !eval[bool](l.browserPage, `document.getElementById("round-cards").contains(document.activeElement)`) {
		t.Error("the next Tab does not lead to the round cards")
	}

	openRanking()
	l.click(`.contest-button`)
	l.waitFor(`document.querySelector(".contest-menu .contest-menu-body") !== null`)
	l.do(chromedp.KeyEvent(kb.Escape))
	l.waitFor(`document.querySelector(".contest-menu").hidden`)
	if !eval[bool](l.browserPage, rankingShown) {
		t.Error("the Escape that closed the contest menu closed the ranking too")
	}

	l.run(`document.getElementById("start-dialog").showModal()`)
	l.do(chromedp.KeyEvent(kb.Escape))
	l.waitFor(`!document.getElementById("start-dialog").open`)
	if !eval[bool](l.browserPage, rankingShown) {
		t.Error("the Escape that closed a dialog closed the ranking too")
	}
	l.do(chromedp.KeyEvent(kb.Escape))
	l.waitFor(`!(` + rankingShown + `)`)
}

func TestCorrectingTheStartFromAFinishBeforeItOpensTheStartCorrection(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(-5 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 [data-open-details]`)
	l.waitFor(`getComputedStyle(document.getElementById("ranking-r1")).display !== "none"`)
	l.waitFor(`document.getElementById("start-correction-r1").open`)
}

func TestARoundsClockStopsAtItsLimitAndItsCardCalmsDownOnceEveryTeamHasAResult(t *testing.T) {
	deps := newFastDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	record(t, deps,
		contest.RoundStarted{RoundID: "r1"},
		contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-90*time.Minute + 2*time.Second)},
	)
	l := openRoundsView(t, deps, "/?lang=fr")
	card := `document.querySelector('.round-card[data-round="r1"]')`

	l.waitFor(card + `.querySelector(".round-clock").textContent === "1:30:00"`)
	l.waitFor(card + `.classList.contains("over-open")`)
	if text := eval[string](l.browserPage, card+`.querySelector(".round-stage").textContent`); !strings.HasPrefix(text, "Terminée · démarrée à ") {
		t.Errorf("the line of a round over with a team to count says %q", text)
	}
	if clock := eval[string](l.browserPage, card+`.querySelector(".round-clock").textContent`); clock != "1:30:00" {
		t.Errorf("the clock went on to %s", clock)
	}

	record(t, deps, contest.CountRecorded{ID: "c1", Number: 1, Pieces: 300, Mode: contest.CountPlaced, Judge: "j1", CountedAt: time.Now()})
	l.waitFor(card + `.classList.contains("over-done")`)
	if text := eval[string](l.browserPage, card+`.querySelector(".round-stage").textContent`); !strings.HasPrefix(text, "Terminée · démarrée à ") {
		t.Errorf("the calm line says %q", text)
	}
}

func TestEnterInAToDoPanelsFieldActsWithThatFieldsButton(t *testing.T) {
	finish := func(id string, number int, at time.Time) contest.Payload {
		return contest.FinishRecorded{FinishID: id, Number: number, TapTime: at, Judge: "j1"}
	}
	count := func(id string, at time.Time) contest.Payload {
		return contest.CountRecorded{ID: id, Number: 1, Pieces: 100, Mode: contest.CountPlaced, CountedAt: at, Judge: "j1"}
	}
	for _, c := range []struct {
		name    string
		reports func(start time.Time) []contest.Payload
		field   string
		typed   string
		check   func(start time.Time, got contest.Payload) bool
	}{
		{"late, new time", func(start time.Time) []contest.Payload {
			return []contest.Payload{finish("i1", 1, start.Add(100*time.Minute))}
		}, "time", "10:20:00", func(start time.Time, got contest.Payload) bool {
			p, ok := got.(contest.FinishTimeCorrected)
			return ok && p.FinishID == "i1" && p.Time.Equal(start.Add(80*time.Minute))
		}},
		{"late, note", func(start time.Time) []contest.Payload {
			return []contest.Payload{finish("i1", 1, start.Add(100*time.Minute))}
		}, "note", "seen", func(_ time.Time, got contest.Payload) bool {
			return got == contest.ReportAccepted{ReportID: "i1", Version: "i1", Note: "seen"}
		}},
		{"unknown, new number", func(start time.Time) []contest.Payload {
			return []contest.Payload{finish("i1", 99, start.Add(time.Hour))}
		}, "number", "2", func(_ time.Time, got contest.Payload) bool {
			return got == withMadeID(contest.FinishNumberCorrected{FinishID: "i1", Corrects: "i1", Number: 2}, got)
		}},
		{"counted, pieces", func(start time.Time) []contest.Payload {
			return []contest.Payload{count("i1", start.Add(91*time.Minute)), count("i2", start.Add(92*time.Minute))}
		}, "pieces", "120", func(_ time.Time, got contest.Payload) bool {
			p, ok := got.(contest.CountAdded)
			return ok && p.Number == 1 && p.Pieces == 120
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			deps := newDeps(t)
			start := liveContest(t, deps)
			record(t, deps, c.reports(start)...)
			l := openRoundsView(t, deps, "/")

			l.click(`#todo-i1 [data-toggle]`)
			l.typeInto(`#todo-i1 input[name=`+c.field+`]`, c.typed+kb.Enter)
			l.waitFor(`document.getElementById("todo-i1").classList.contains("decided")`)
			if got := lastEvent(deps).Payload; !c.check(start, got) {
				t.Errorf("Enter logged %#v", got)
			}
		})
	}
}

func TestEnterInTheNoteOfAPanelWithNothingToAcceptDoesNothing(t *testing.T) {
	for _, c := range []struct {
		name   string
		report func(start time.Time) contest.Payload
	}{
		{"before the start", func(start time.Time) contest.Payload {
			return contest.FinishRecorded{FinishID: "i1", Number: 1, TapTime: start.Add(-5 * time.Minute), Judge: "j1"}
		}},
		{"unknown finish", func(start time.Time) contest.Payload {
			return contest.FinishRecorded{FinishID: "i1", Number: 99, TapTime: start.Add(time.Hour), Judge: "j1"}
		}},
		{"unknown count", func(start time.Time) contest.Payload {
			return contest.CountRecorded{ID: "i1", Number: 99, Pieces: 100, Mode: contest.CountPlaced, CountedAt: start.Add(91 * time.Minute), Judge: "j1"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			deps := newDeps(t)
			record(t, deps, c.report(liveContest(t, deps)))
			l := openRoundsView(t, deps, "/")
			l.run(`window.posts = 0; const send = window.fetch; window.fetch = (url, options) => { if (options?.method === "POST") window.posts++; return send(url, options); }`)

			l.click(`#todo-i1 [data-toggle]`)
			l.typeInto(`#todo-i1 input[name=note]`, "to check"+kb.Enter)
			if posts := eval[int](l.browserPage, `window.posts`); posts != 0 {
				t.Errorf("Enter sent %d decisions", posts)
			}

			l.click(`#todo-i1 .todo-actions > button.danger`)
			l.waitFor(`document.getElementById("todo-i1").classList.contains("decided")`)
		})
	}
}

const lateLineStillFlagged = `(() => {
	const line = document.getElementById("todo-f1");
	return line.classList.contains("open") && !line.classList.contains("decided") && !line.querySelector(".todo-done").hidden &&
		document.querySelectorAll("#todo-f1").length === 1;
})()`

func (l laptop) shownLines() string {
	l.t.Helper()
	return eval[string](l.browserPage, `[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).map((li) => li.id).join(" ")`)
}

func (l laptop) wantText(selector string, parts ...string) {
	l.t.Helper()
	text := l.text(selector)
	for _, part := range parts {
		if !strings.Contains(text, part) {
			l.t.Errorf("%s says %q, without %q", selector, text, part)
		}
	}
}

func TestALateFinishCorrectedToATimeStillLateStaysToDecide(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=time]`, "10:35:00"+kb.Enter)
	l.waitFor(lateLineStillFlagged)
	l.wantText("#todo-f1 .todo-done", "Time corrected: 10:35:00 (1:35:00), but still flagged", "Undo")
	l.wantText("#todo-f1 .todo-why", "10:35:00", "1:35:00 after the start")
	if !eval[bool](l.browserPage, `document.activeElement === document.querySelector("#todo-f1 .todo-done")`) {
		t.Error("the focus is not on what the correction did")
	}

	l.typeInto(`#todo-f1 input[name=note]`, "half typed")
	l.waitForRefresh()
	l.waitForRefresh()
	if !eval[bool](l.browserPage, lateLineStillFlagged+` && document.querySelector("#todo-f1 input[name=note]").value === "half typed"`) {
		t.Fatal("a live refresh changed the line being decided")
	}

	l.click(`#todo-f1 [data-toggle]`)
	l.waitForRefresh()
	l.wantText("#todo-f1 .todo-done", "Time corrected: 10:35:00", "Undo")
	l.click(`#todo-f1 [data-toggle]`)

	l.typeInto(`#todo-f1 input[name=time]`, "10:33:00")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(`document.querySelector("#todo-f1 .todo-why").innerText.includes("1:33:00 after the start")`)
	l.wantText("#todo-f1 .todo-done", "Time corrected: 10:33:00 (1:33:00), but still flagged")

	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if text := l.text("#todo-f1 .todo-done"); !strings.Contains(text, "Accepted") || strings.Contains(text, "flagged") {
		t.Errorf("the accepted line says %q", text)
	}
	if _, open := openFlags(deps)["f1"]; open {
		t.Error("the accepted finish is still flagged")
	}
}

func TestUndoingACorrectionStillFlaggedShowsTheLineAsItWas(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=time]`, "10:35:00")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(lateLineStillFlagged)
	l.click(`#todo-f1 [data-undo]`)
	l.waitFor(`document.querySelector("#todo-f1 .todo-done").hidden`)
	l.wantText("#todo-f1 .todo-why", "10:40:00", "1:40:00 after the start")
	if time := eval[string](l.browserPage, `document.querySelector("#todo-f1 input[name=time]").value`); time != "10:40:00" {
		t.Errorf("the new time starts from %q after Undo", time)
	}

	l.waitForRefresh()
	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=time]`, "10:20:00")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if text := l.text("#todo-f1 .todo-done"); !strings.Contains(text, "Time corrected: 10:20:00") || strings.Contains(text, "flagged") {
		t.Errorf("the settled line says %q", text)
	}
}

func TestTheFocusStaysOnItsButtonThroughRefreshesOfTheToDoList(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")
	staysOn := func(selector string) {
		t.Helper()
		l.run(fmt.Sprintf(`window.shownBefore = document.querySelector(%q)`, selector))
		l.waitFor(fmt.Sprintf(`document.querySelector(%q) !== window.shownBefore`, selector))
		if !eval[bool](l.browserPage, fmt.Sprintf(`document.activeElement === document.querySelector(%q)`, selector)) {
			t.Errorf("a refresh took the focus from %s to %s", selector, eval[string](l.browserPage, `document.activeElement.outerHTML.slice(0, 200)`))
		}
	}

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.click(`#todo-f1 [data-undo]`)
	l.waitFor(`!document.getElementById("todo-f1").classList.contains("decided")`)
	staysOn(`#todo-f1 [data-toggle]`)

	for _, selector := range []string{`#todo-f1 a.num`, `#todo-missing-r1 [data-toggle]`, `[data-filter="all"]`, `[data-filter="r1"]`} {
		l.do(chromedp.Focus(selector))
		staysOn(selector)
	}

	l.click(`#todo-missing-r1 [data-toggle]`)
	for _, selector := range []string{`#todo-team-2 a.num`, `#todo-team-2 [data-open-form="count"]`, `#todo-team-2 [data-open-form="finish"]`} {
		l.do(chromedp.Focus(selector))
		staysOn(selector)
	}

	l.click(`#todo-team-2 [data-open-form="count"]`)
	l.typeInto(`#todo-team-2 [data-form="count"] input[name=pieces]`, "12")
	l.click(`#todo-team-2 [data-form="count"] button.primary`)
	l.waitFor(`document.getElementById("todo-team-2").classList.contains("decided")`)
	l.click(`#todo-team-2 [data-undo]`)
	l.waitFor(`!document.getElementById("todo-team-2").classList.contains("decided")`)
	staysOn(`#todo-team-2 [data-open-form="count"]`)
}

func TestANumberCorrectedToOneStillFlaggedKeepsItsLineInPlaceAndInView(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "first", Number: 1, TapTime: start.Add(30 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "d1", Number: 1, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "d2", Number: 1, TapTime: start.Add(50 * time.Minute), Judge: "j1"},
	)
	l := openRoundsView(t, deps, "/?lang=fr")
	const lines = "todo-d1 todo-d2 todo-missing-r1"
	correct := func(number, wantReason string) {
		t.Helper()
		l.typeInto(`#todo-d2 input[name=number]`, number)
		l.click(`#todo-d2 button[formaction$="/correct-number"]`)
		l.waitFor(fmt.Sprintf(`document.querySelector("#todo-d2 .todo-done").innerText.includes(%q)`, "Numéro corrigé : "+number+", mais l'alerte reste"))
		l.wantText("#todo-d2 .todo-tags", wantReason)
		l.waitForRefresh()
		if shown := l.shownLines(); shown != lines {
			t.Errorf("number %s: the filter shows %q, want %q", number, shown, lines)
		}
	}

	l.click(`[data-filter="r1"]`)
	l.click(`#todo-d2 [data-toggle]`)
	correct("99", "Numéro inconnu")
	l.wantText("#todo-d2 .todo-why", "Aucune équipe n'a ce numéro")
	correct("1", "Numéro déjà arrivé")
	correct("98", "Numéro inconnu")
	if !eval[bool](l.browserPage, `document.documentElement.scrollWidth <= window.innerWidth`) {
		t.Error("the page overflows at 1024 px")
	}

	l.click(`#todo-d2 [data-undo]`)
	l.waitFor(`document.querySelector("#todo-d2 .todo-done").hidden`)
	l.wantText("#todo-d2 .todo-tags", "Numéro déjà arrivé")
	if shown := l.shownLines(); shown != lines {
		t.Errorf("after Undo the filter shows %q, want %q", shown, lines)
	}
}

func TestAListAskedForBeforeACorrectionDoesNotOverwriteItsResult(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")
	l.run(`window.release = null;
		window.reasons = [];
		const send = window.fetch;
		window.fetch = async (url, options) => {
			const response = await send(url, options);
			if (String(url).includes("/rounds/todo") && !window.release) await new Promise((resolve) => { window.release = resolve; });
			return response;
		};
		document.getElementById("todo-body").addEventListener("refreshed", () => reasons.push(document.querySelector("#todo-f1 .todo-why").innerText))`)
	l.waitFor(`window.release !== null`)

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=time]`, "10:35:00")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(lateLineStillFlagged)
	l.click(`#todo-f1 [data-toggle]`)
	l.run(`window.reasons = []; window.release()`)
	l.waitFor(`window.reasons.length >= 2`)
	if stale := eval[bool](l.browserPage, `window.reasons.some((reason) => reason.includes("1:40:00"))`); stale {
		t.Error("the older list put the old time back")
	}
}

func TestACorrectionWhoseListCannotBeFetchedGreysItsLine(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")
	l.run(`const send = window.fetch;
		window.fetch = (url, options) => String(url).includes("/rounds/todo") ? Promise.reject(new TypeError("offline")) : send(url, options)`)

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=time]`, "10:35:00")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.wantText("#todo-f1 .todo-done", "Time corrected: 10:35:00", "Undo")
}

// elsewhere decides on a finish as another page of the organizer would.
func elsewhere(t *testing.T, deps server.Deps, id, action string, form url.Values) {
	t.Helper()
	form.Set("version", currentReport(deps, id).Version)
	if code, answer := fetch(t, server.NewLocalhostRouter(deps), "/reports/"+id+"/"+action, form); code != http.StatusOK {
		t.Fatalf("%s elsewhere answered %d %+v", action, code, answer)
	}
}

func TestAcceptingAFinishCorrectedMeanwhileIsRefusedAndShowsItAsItNowIs(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "checked")
	elsewhere(t, deps, "f1", "correct-time", url.Values{"time": {"10:35:00"}})
	l.waitForRefresh()
	l.wantText("#todo-f1 .todo-why", "1:40:00 after the start")
	logged := len(deps.Contests.Current().Events())

	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.querySelector("#todo-f1 .form-error")?.checkVisibility() === true`)
	l.wantText("#todo-f1 .form-error", correctedMeanwhile)
	l.wantText("#todo-f1 .todo-why", "10:35:00", "1:35:00 after the start")
	if after := len(deps.Contests.Current().Events()); after != logged {
		t.Fatalf("the refused Accept logged %d events", after-logged)
	}
	kept := `document.querySelector("#todo-f1 input[name=note]").value === "checked" && document.querySelector("#todo-f1 input[name=time]").value === "10:35:00"`
	if !eval[bool](l.browserPage, kept) {
		t.Error("the line lost the note typed, or does not start from the corrected time")
	}
	l.waitForRefresh()
	l.wantText("#todo-f1 .form-error", correctedMeanwhile)

	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if _, open := openFlags(deps)["f1"]; open {
		t.Error("the finish accepted as it now is, is still flagged")
	}
}

func TestDecidingOnAFinishSettledMeanwhileGreysItsLineWithTheReason(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	elsewhere(t, deps, "f1", "correct-time", url.Values{"time": {"10:20:00"}})
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.wantText("#todo-f1 .todo-done", correctedMeanwhile)
	if !eval[bool](l.browserPage, `document.querySelector("#todo-f1 [data-undo]").hidden`) {
		t.Error("Undo is offered for a decision that was refused")
	}
}

func TestAnAcceptedFinishCorrectedToATimeStillLateIsFlaggedAgain(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.do(chromedp.Reload(), chromedp.WaitReady(chromedp.CSS("#todo-body")))
	if eval[bool](l.browserPage, `document.getElementById("todo-f1") !== null`) {
		t.Fatal("the accepted finish is still to do")
	}

	l.do(chromedp.Navigate(eval[string](l.browserPage, `location.origin`)+"/log?round=r1&number=1"), chromedp.WaitVisible(".log-detail .log-fold summary"))
	l.click(".log-detail .log-fold summary")
	l.typeInto(`form[data-fix] input[name=time]`, "10:35:00"+kb.Enter)
	l.waitFor(`document.querySelector(".log-detail .fix-state")?.textContent.includes("finished at 10:35:00")`)
	l.do(chromedp.Navigate(eval[string](l.browserPage, `location.origin`)+"/"), chromedp.WaitReady(chromedp.CSS("#todo-body")))
	l.wantText("#todo-f1 .todo-why", "1:35:00 after the start")
	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if _, open := openFlags(deps)["f1"]; open {
		t.Error("the finish accepted again is still flagged")
	}
}

func TestUndoOfADecisionOnAFinishCorrectedSinceIsRefusedAndShowsItAsItNowIs(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	elsewhere(t, deps, "f1", "correct-time", url.Values{"time": {"10:35:00"}})
	l.click(`#todo-f1 [data-undo]`)
	l.waitFor(`document.querySelector("#todo-f1 .form-error")?.checkVisibility() === true`)
	l.wantText("#todo-f1 .form-error", correctedMeanwhile)
	l.wantText("#todo-f1 .todo-why", "1:35:00 after the start")
	if !eval[bool](l.browserPage, `document.querySelector("#todo-f1 .todo-done").hidden && !document.getElementById("todo-f1").classList.contains("decided")`) {
		t.Error("the line still shows the decision as made")
	}
}

func TestTheResultsExportFollowsTheStartsAndTheOpenFlagsWithoutMoving(t *testing.T) {
	deps := newFastDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	l := openRoundsView(t, deps, "/?lang=fr")
	const button = `.rounds-head a[href^="/export/results.csv"]`
	place := func(selector string) string {
		return eval[string](l.browserPage, fmt.Sprintf(`JSON.stringify(document.querySelector(%q).getBoundingClientRect())`, selector))
	}
	disabledAt, cardsAt := place(".rounds-head button:disabled"), place("#round-cards")

	start := time.Now().Add(-time.Hour)
	record(t, deps, contest.RoundStarted{RoundID: "r1"}, contest.RoundStartCorrected{RoundID: "r1", StartedAt: start})
	l.waitFor(fmt.Sprintf(`document.querySelector(%q) !== null`, button))
	if text := l.text(".results-warning"); text != "" {
		t.Errorf("without a flag it warns %q", text)
	}

	l.run(fmt.Sprintf(`document.querySelector(%q).focus()`, button))
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 99, TapTime: start.Add(time.Minute), Judge: "j1"})
	l.waitFor(`document.querySelector(".results-warning").innerText === "Provisoire : 1 alerte ouverte"`)
	if !eval[bool](l.browserPage, fmt.Sprintf(`document.activeElement === document.querySelector(%q)`, button)) {
		t.Error("the refresh took the focus from the export")
	}
	if now := place(button); now != disabledAt {
		t.Errorf("the export moved from %s to %s", disabledAt, now)
	}
	if now := place("#round-cards"); now != cardsAt {
		t.Errorf("the cards moved from %s to %s", cardsAt, now)
	}

	record(t, deps, contest.FinishDiscarded{FinishID: "f1"})
	l.waitFor(`document.querySelector(".results-warning").innerText === ""`)
}
