package server_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// laptop drives the rounds view in a headless Chrome at the smallest supported width.
type laptop struct {
	t   *testing.T
	ctx context.Context
}

func openRoundsView(t *testing.T, deps server.Deps, path string) laptop {
	t.Helper()
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	l := laptop{t: t, ctx: apptest.Browser(t, 40*time.Second)}
	l.do(chromedp.EmulateViewport(1024, 768), chromedp.Navigate(base+path), chromedp.WaitReady(chromedp.CSS("#todo-body")))
	return l
}

func (l laptop) do(actions ...chromedp.Action[chromedp.Void]) {
	l.t.Helper()
	if err := chromedp.Do(l.ctx, actions...); err != nil {
		l.t.Fatal(err)
	}
}

func evalIn[T any](l laptop, js string) T {
	l.t.Helper()
	value, err := chromedp.Run(l.ctx, chromedp.Evaluate[T](js))
	if err != nil {
		l.t.Fatalf("%s: %v", js, err)
	}
	return value
}

func (l laptop) text(js string) string { l.t.Helper(); return evalIn[string](l, js) }
func (l laptop) is(js string) bool     { l.t.Helper(); return evalIn[bool](l, js) }
func (l laptop) count(js string) int   { l.t.Helper(); return evalIn[int](l, js) }

// waitFor polls js until it is true; an error, such as the page being reloaded under it, is tried again.
func (l laptop) waitFor(js string) {
	l.t.Helper()
	var err error
	for deadline := time.Now().Add(6 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		var ok bool
		if ok, err = chromedp.Run(l.ctx, chromedp.Evaluate[bool](js)); err == nil && ok {
			return
		}
	}
	l.t.Fatalf("still not true: %s (%v)", js, err)
}

func (l laptop) click(selector string) { l.t.Helper(); l.do(chromedp.Click(chromedp.CSS(selector))) }

func (l laptop) typeInto(selector, text string) {
	l.t.Helper()
	l.do(chromedp.SetValue(chromedp.CSS(selector), ""), chromedp.SendKeys(chromedp.CSS(selector), text))
}

// waitForRefresh waits until the to-do list has been fetched again at least once.
func (l laptop) waitForRefresh() {
	l.t.Helper()
	l.is(`window.refreshes = 0; document.getElementById("todo-body").addEventListener("refreshed", () => window.refreshes++); true`)
	l.waitFor(`window.refreshes >= 1`)
}

func TestRoundsViewStartsARoundOnlyAfterItsConfirmation(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	l := openRoundsView(t, deps, "/")

	l.click(`[data-open-dialog="start-r1"]`)
	l.waitFor(`document.getElementById("start-r1").open`)
	if text := l.text(`document.getElementById("start-r1").innerText`); !strings.Contains(text, "cannot be undone") || !strings.Contains(text, "1 teams, 90 min") {
		t.Errorf("the confirmation says %q", text)
	}
	l.click(`#start-r1 button[formmethod="dialog"]`)
	l.waitFor(`!document.getElementById("start-r1").open`)
	if deps.Store.State().Rounds[0].Started() {
		t.Fatal("Don't start started the round")
	}

	l.click(`[data-open-dialog="start-r1"]`)
	l.click(`#start-r1 button.primary`)
	l.waitFor(`document.querySelector('.round-card[data-round="r1"]')?.classList.contains("stage-running") === true`)
	if !deps.Store.State().Rounds[0].Started() || deps.Store.State().Rounds[1].Started() {
		t.Errorf("rounds %+v", deps.Store.State().Rounds)
	}
	l.waitFor(`document.querySelector('.round-card[data-round="r1"] [data-clock]').textContent !== "0:00:00"`)
}

func TestDecidingAFlagGreysItsLineWithUndoUntilTheNextReload(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/")

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "checked with the judge")
	l.click(`#todo-f1 button[formaction$="/accept"]`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	if text := l.text(`document.querySelector("#todo-f1 .todo-done").innerText`); !strings.Contains(text, "Accepted") || !strings.Contains(text, "Undo") {
		t.Errorf("the decided line says %q", text)
	}
	if got := lastEvent(deps).Payload; got != (contest.ItemAccepted{ItemID: "f1", Note: "checked with the judge"}) {
		t.Errorf("logged %#v", got)
	}

	l.waitForRefresh()
	l.waitForRefresh()
	if !l.is(`document.getElementById("todo-f1")?.classList.contains("decided") === true`) {
		t.Fatal("the decided line left at a live refresh")
	}

	l.click(`#todo-f1 [data-undo]`)
	l.waitFor(`!document.getElementById("todo-f1").classList.contains("decided")`)
	if got := lastEvent(deps).Payload; got != (contest.ItemAcceptanceWithdrawn{ItemID: "f1"}) {
		t.Errorf("Undo logged %#v", got)
	}
	if _, open := openFlags(deps)["f1"]; !open {
		t.Error("the flag is not back after Undo")
	}

	l.click(`#todo-f1 [data-toggle]`)
	l.click(`#todo-f1 button.danger`)
	l.waitFor(`document.getElementById("todo-f1").classList.contains("decided")`)
	l.do(chromedp.Reload(), chromedp.WaitReady(chromedp.CSS("#todo-body")))
	if l.is(`document.getElementById("todo-f1") !== null`) {
		t.Error("the decided line is still there after a reload")
	}
}

func TestARefusedDecisionKeepsWhatWasTypedAndSaysWhyBesideIt(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	l := openRoundsView(t, deps, "/?lang=fr")
	before := len(deps.Store.Events())

	l.click(`#todo-f1 [data-toggle]`)
	l.typeInto(`#todo-f1 input[name=note]`, "à vérifier")
	l.typeInto(`#todo-f1 input[name=time]`, "midi")
	l.click(`#todo-f1 button[formaction$="/correct-time"]`)
	l.waitFor(`!document.querySelector("#todo-f1 .form-error").hidden`)
	if text := l.text(`document.querySelector("#todo-f1 .form-error").innerText`); text != "Saisissez l'heure au format HH:MM:SS." {
		t.Errorf("error %q", text)
	}
	kept := `document.querySelector("#todo-f1 input[name=time]").value === "midi" && document.querySelector("#todo-f1 input[name=note]").value === "à vérifier" && !document.querySelector("#todo-f1 .todo-panel").hidden`
	if !l.is(kept) {
		t.Error("the refused decision lost what was typed or closed its panel")
	}
	if after := len(deps.Store.Events()); after != before {
		t.Errorf("a refused decision logged %d events", after-before)
	}
}

func TestTheToDoListRefreshesWhileAPanelIsOpenKeepingWhatIsTyped(t *testing.T) {
	deps := newDeps(t)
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
	if !l.is(kept) {
		t.Error("the refresh lost the open panel, what was typed or the focus")
	}
	order := l.text(`[...document.querySelectorAll(".todo-list > li")].map((li) => li.id).join(" ")`)
	if order != "todo-f1 todo-f3 todo-missing-r1" {
		t.Errorf("lines in order %q", order)
	}
	l.waitFor(`document.querySelector("#app-status .status-todo").textContent === "To do: 3"`)
}

func TestAddingACountToATeamStillToCount(t *testing.T) {
	deps := newDeps(t)
	liveContest(t, deps)
	l := openRoundsView(t, deps, "/")
	if text := l.text(`document.querySelector("#todo-missing-r1 [data-group-text]").textContent`); text != "Solo: 3 teams still to count" {
		t.Errorf("grouped line %q", text)
	}

	l.click(`#todo-missing-r1 [data-toggle]`)
	l.click(`#todo-team-3 [data-open-form="finish"]`)
	if now := l.text(`document.querySelector('#todo-team-3 form[data-form="finish"] input[name=time]').value`); len(now) != 8 || now[2] != ':' {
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
	if !l.is(`document.getElementById("todo-team-2").classList.contains("decided")`) {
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
	deps := newDeps(t)
	apptest.SetSetup(t, deps, contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day", Date: "2026-12-20"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duos du samedi après-midi, manche de qualification", PieceTotal: 1000, TimeLimitSeconds: 7200},
			{ID: "r3", Name: "Équipes", PieceTotal: 2000, TimeLimitSeconds: 10800},
		},
	})
	if _, err := deps.Store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		for n := 1; n <= 65; n++ {
			setup = setup.WithTeam(n, "r1", fmt.Sprintf("Participante au nom assez long numéro %d", n))
		}
		setup = setup.WithTeam(101, "r2", "Duo A")
		return setup.WithTeam(201, "r3", "Équipe A"), nil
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

	lines := l.text(`[...document.querySelectorAll(".todo-list > li")].map((li) => li.id).join(" ")`)
	want := "todo-u1 todo-late21 todo-late22 todo-late23 todo-late24 todo-late25 todo-dup1 todo-missing-r1 todo-e1"
	if lines != want {
		t.Errorf("lines\n got %s\nwant %s", lines, want)
	}
	if text := l.text(`document.querySelector("#todo-missing-r1 [data-group-text]").textContent`); text != "Solo : 40 équipes encore à compter" {
		t.Errorf("grouped line %q", text)
	}
	if got := l.text(`document.querySelector('.round-card[data-round="r1"] .card-todo').textContent`); got != "7 à faire" {
		t.Errorf("Solo's card counts %q", got)
	}
	l.waitFor(`document.querySelector("#app-status .status-todo").textContent === "À faire : 9"`)
	if running := l.count(`document.querySelectorAll(".round-card.stage-running").length`); running != 2 {
		t.Errorf("%v running rounds shown", running)
	}

	fits := `(() => {
		const group = document.getElementById("todo-missing-r1").getBoundingClientRect();
		return group.height < 100 && document.documentElement.scrollWidth <= window.innerWidth;
	})()`
	if !l.is(fits) {
		t.Error("the grouped line is not one line, or the page overflows at 1024 px")
	}

	l.click(`[data-filter="r2"]`)
	if shown := l.text(`[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).map((li) => li.id).join(" ")`); shown != "todo-e1" {
		t.Errorf("the Duos filter shows %q", shown)
	}
	l.waitForRefresh()
	if shown := l.count(`[...document.querySelectorAll(".todo-list > li")].filter((li) => !li.hidden).length`); shown != 1 {
		t.Error("the filter did not hold through a refresh")
	}

	l.click(`[data-filter="all"]`)
	l.click(`#todo-missing-r1 [data-toggle]`)
	if teams := l.count(`document.querySelectorAll("#todo-missing-r1 .todo-team-row").length`); teams != 40 {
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
