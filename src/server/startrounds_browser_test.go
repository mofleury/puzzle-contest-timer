package server_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const (
	startButton     = "#start-dialog .primary"
	severalLink     = "[data-start-several]"
	startDialogOpen = `document.getElementById("start-dialog").open`
)

func tickBox(roundID string) string {
	return fmt.Sprintf(`#start-dialog [data-row=%q] input`, roundID)
}

// startRows describes the dialog's rows shown: "x" ticked, "-" not, "!" when it cannot be changed.
func (l laptop) startRows() string {
	l.t.Helper()
	return eval[string](l.browserPage, `[...document.querySelectorAll("#start-dialog [data-row]")].filter((row) => row.checkVisibility()).map((row) => {
		const box = row.querySelector("input");
		return (box.checked ? "x" : "-") + (box.disabled ? "!" : "") + " " + row.querySelector(".pick-name").textContent + " (" + row.querySelector(".pick-meta").textContent + ")";
	}).join("\n")`)
}

func (l laptop) wantRows(want ...string) {
	l.t.Helper()
	if got := l.startRows(); got != strings.Join(want, "\n") {
		l.t.Errorf("rows\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

func (l laptop) wantStart(title, button string) {
	l.t.Helper()
	if got := eval[string](l.browserPage, `document.querySelector("#start-dialog h2").textContent`); got != title {
		l.t.Errorf("title %q, want %q", got, title)
	}
	if got := eval[string](l.browserPage, `(b => b.textContent + (b.disabled ? " (disabled)" : ""))(document.querySelector("#start-dialog .primary"))`); got != button {
		l.t.Errorf("start button %q, want %q", got, button)
	}
}

func (l laptop) placeOf(selector string) string {
	l.t.Helper()
	return eval[string](l.browserPage, fmt.Sprintf(`JSON.stringify(document.querySelector(%q).getBoundingClientRect())`, selector))
}

func (l laptop) waitForStarted(deps server.Deps, want string) {
	l.t.Helper()
	l.waitFor(`!` + startDialogOpen + ` && document.querySelectorAll(".stage-running").length === ` + fmt.Sprint(len(strings.Fields(want))))
	if got := startedRounds(deps); got != want {
		l.t.Errorf("started %q, want %q", got, want)
	}
}

func TestACardsStartDialogStartsTheOtherRoundsTickedAtTheSameInstant(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo", "Duos", "Équipes", "Enfants")
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 2, "r2", "Paul", "Zoé")
	addTeam(t, deps, 3, "r2", "Max", "Eva")
	l := openRoundsView(t, deps, "/?lang=fr")

	l.click(`[data-start-round="r2"]`)
	l.waitFor(startDialogOpen)
	if text := eval[string](l.browserPage, `document.activeElement.textContent`); text != "Ne pas démarrer" {
		t.Errorf("the focus is on %q", text)
	}
	l.wantRows("x! Duos (2 équipes · 90 min)", "- Solo (1 équipe · 90 min)", "- Équipes (0 équipes · 90 min)", "- Enfants (0 équipes · 90 min)")
	l.wantStart("Démarrer « Duos » ?", "Démarrer maintenant")
	at := l.placeOf(startButton)

	l.click(tickBox("r1"))
	l.wantStart("Démarrer « Duos » et 1 autre ?", "Démarrer les 2 manches maintenant")
	l.click(tickBox("r3"))
	l.wantStart("Démarrer « Duos » et 2 autres ?", "Démarrer les 3 manches maintenant")
	if text := l.text("#start-dialog .start-text"); !strings.HasPrefix(text, "3 manches, 3 équipes. ") {
		t.Errorf("the dialog says %q", text)
	}
	l.click(tickBox("r1"))
	l.do(chromedp.KeyEvent(kb.Enter))
	if now := l.placeOf(startButton); now != at {
		t.Errorf("the start button moved from %s to %s", at, now)
	}
	l.click(startButton)
	l.waitForStarted(deps, "r2 r3")
	rounds := deps.Contests.Current().State().Rounds
	if !rounds[1].StartedAt.Equal(rounds[2].StartedAt) {
		t.Errorf("started at %v and %v", rounds[1].StartedAt, rounds[2].StartedAt)
	}
}

func TestTheLinkOpensTheDialogWithNothingTickedWhileTwoRoundsWait(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo", "Duos", "Équipes")
	l := openRoundsView(t, deps, "/?lang=fr")
	exportAt := l.placeOf(".rounds-head > :last-child")

	l.click(severalLink)
	l.waitFor(startDialogOpen)
	l.wantRows("- Solo (0 équipes · 90 min)", "- Duos (0 équipes · 90 min)", "- Équipes (0 équipes · 90 min)")
	l.wantStart("Démarrer plusieurs manches ensemble", "Démarrer maintenant (disabled)")
	l.click(tickBox("r2"))
	l.wantStart("Démarrer « Duos » ?", "Démarrer maintenant")
	l.do(chromedp.KeyEvent(kb.Escape))
	l.waitFor(`!` + startDialogOpen)
	if !eval[bool](l.browserPage, `document.activeElement.matches("[data-start-several]")`) {
		t.Error("Escape does not give the focus back to the link")
	}

	l.do(chromedp.KeyEvent(kb.Enter))
	l.waitFor(startDialogOpen)
	l.wantStart("Démarrer plusieurs manches ensemble", "Démarrer maintenant (disabled)")
	l.do(chromedp.KeyEvent(kb.Tab, chromedp.KeyModifiers(kb.ModifierShift)), chromedp.KeyEvent(" "))
	l.wantStart("Démarrer « Équipes » ?", "Démarrer maintenant")
	l.do(chromedp.KeyEvent(kb.Tab), chromedp.KeyEvent(kb.Tab), chromedp.KeyEvent(kb.Enter))
	l.waitForStarted(deps, "r3")

	if !eval[bool](l.browserPage, `document.querySelector("[data-start-several]").checkVisibility()`) {
		t.Error("the link is gone with two rounds waiting")
	}
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	l.waitFor(`!document.querySelector("[data-start-several]").checkVisibility()`)
	if now := l.placeOf(".rounds-head > :last-child"); now != exportAt {
		t.Errorf("the export moved from %s to %s", exportAt, now)
	}
	l.click(`[data-start-round="r1"]`)
	l.waitFor(startDialogOpen)
	l.wantRows()
	l.wantStart("Démarrer « Solo » ?", "Démarrer maintenant")
}

func TestTheOpenStartDialogFollowsWhatHappensElsewhereWithoutMoving(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	deps.Timings = fastTimings()
	waitingRounds(t, deps, "Solo", "Duos", "Équipes", "Enfants")
	l := openRoundsView(t, deps, "/?lang=fr")
	l.click(`[data-start-round="r1"]`)
	l.waitFor(startDialogOpen)
	l.click(tickBox("r2"))
	l.click(tickBox("r3"))
	l.click(tickBox("r4"))
	l.run(`document.querySelector('#start-dialog [data-row="r3"] input').focus()`)
	places := func() []string {
		return []string{l.placeOf(startButton), l.placeOf(tickBox("r2")), l.placeOf(tickBox("r3")), l.placeOf(tickBox("r4"))}
	}
	before := places()

	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	if _, err := deps.Contests.Current().ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		setup.Rounds[2].Name = "Équipes de quatre adultes et enfants, puzzle de mille pièces, grande salle"
		setup.Rounds = append(setup.Rounds[:3], contest.RoundSetup{ID: "r5", Name: "Ajoutée", PieceTotal: 500, TimeLimitSeconds: 5400})
		return setup, nil
	}); err != nil {
		t.Fatal(err)
	}
	l.waitFor(`document.querySelector('#start-dialog [data-row="r4"] input').disabled`)
	l.wantRows("x! Solo (0 équipes · 90 min)", "-! Duos (déjà démarrée à 09:00:00)",
		"x Équipes de quatre adultes et enfants, puzzle de mille pièces, grande salle (0 équipes · 90 min)", "-! Enfants (ne fait plus partie du concours)")
	l.wantStart("Démarrer « Solo » et 1 autre ?", "Démarrer les 2 manches maintenant")
	if after := places(); !slices.Equal(after, before) {
		t.Errorf("moved from\n%s\nto\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
	}
	if !eval[bool](l.browserPage, `document.activeElement === document.querySelector('#start-dialog [data-row="r3"] input')`) {
		t.Error("the refresh took the focus from its checkbox")
	}

	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	l.waitFor(`document.querySelector("#start-dialog h2").textContent.startsWith("Démarrer « Équipes")`)
	l.click(startButton)
	l.waitForStarted(deps, "r1 r2 r3")
	if text := l.text(".error"); text != "" {
		t.Errorf("the page says %q", text)
	}
}

// staleFetches keeps the page as it is: its fetches fail from now on.
const staleFetches = `window.fetch = () => Promise.reject(new Error("offline"))`

func TestARoundStartedElsewhereJustBeforeTheTapIsToldAndTheOthersStart(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	deps.Timings = fastTimings()
	waitingRounds(t, deps, "Solo", "Duos")
	l := openRoundsView(t, deps, "/?lang=fr")
	l.click(`[data-start-round="r1"]`)
	l.click(tickBox("r2"))
	l.run(staleFetches)
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	now = now.Add(time.Minute)
	l.click(startButton)
	l.waitForStarted(deps, "r1 r2")
	if text := l.text(".error"); text != "Cette action n'a pas démarré : « Solo » (déjà démarrée à 09:00:00)." {
		t.Errorf("the page says %q", text)
	}
}

func TestASecondTapWhileTheStartIsAnsweredPostsNothing(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo", "Duos")
	router := server.NewLocalhostRouter(deps)
	var posts atomic.Int32
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			posts.Add(1)
			time.Sleep(600 * time.Millisecond)
		}
		router.ServeHTTP(w, r)
	})
	l := laptop{openPage(t, 1024, 768)}
	l.open(apptest.Serve(t, slow, deps)+"/?lang=fr", severalLink)
	l.click(severalLink)
	l.click(tickBox("r1"))
	l.click(tickBox("r2"))
	l.run(`{ const button = document.querySelector("#start-dialog .primary"); button.click(); setTimeout(() => button.click(), 200); }`)
	l.waitForStarted(deps, "r1 r2")
	if n := posts.Load(); n != 1 {
		t.Errorf("%d posts", n)
	}
	if text := l.text(".error"); text != "" {
		t.Errorf("the page says %q", text)
	}
}

func TestACardLeftStaleSaysThatItsRoundHasStarted(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	waitingRounds(t, deps, "Solo")
	l := openRoundsView(t, deps, "/?lang=fr")
	l.click(`[data-start-round="r1"]`)
	l.waitFor(startDialogOpen)
	l.do(chromedp.KeyEvent(kb.Escape))
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	l.waitFor(`document.getElementById("start-data") !== null && (async () => (await (await fetch("/rounds/to-start")).json()).rounds[0].stage === "running")()`)
	l.click(`[data-start-round="r1"]`)
	l.waitFor(startDialogOpen + ` && document.querySelector("#start-dialog .primary").disabled`)
	l.wantStart("Démarrer « Solo » ?", "Démarrer maintenant (disabled)")
	if text := l.text("#start-dialog .start-text"); text != "Cette manche a déjà démarré à 09:00:00." {
		t.Errorf("the dialog says %q", text)
	}
}

func TestTheDialogClosesWhenAnotherContestIsOpened(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo", "Duos")
	folder, err := deps.Contests.Create("Autre")
	if err != nil {
		t.Fatal(err)
	}
	l := openRoundsView(t, deps, "/?lang=fr")
	l.click(severalLink)
	l.waitFor(startDialogOpen)
	if err := deps.Contests.Switch(folder); err != nil {
		t.Fatal(err)
	}
	l.waitFor(`!` + startDialogOpen + ` && document.querySelector(".contest-stale").checkVisibility()`)
}

func TestTheDialogNamesWhoPlaysInSeveralRoundsAtOnce(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo", "Duos", "Équipes", "Enfants")
	addTeam(t, deps, 101, "r1", "Anna")
	addTeam(t, deps, 201, "r2", "Anna", "Zoé")
	addTeam(t, deps, 401, "r4", "Zoé")
	for i, name := range []string{"Ali", "Béa", "Carl", "Dora"} {
		addTeam(t, deps, 102+i, "r1", name)
		addTeam(t, deps, 301+i, "r3", name)
	}
	l := openRoundsView(t, deps, "/?lang=fr")
	warning := func() string { return strings.ReplaceAll(l.text("#start-dialog .start-shared"), "\n\n", "\n") }

	l.click(severalLink)
	l.waitFor(startDialogOpen)
	at := l.placeOf(startButton)
	l.click(tickBox("r1"))
	if text := warning(); text != "" {
		t.Errorf("with Solo alone it warns %q", text)
	}
	l.click(tickBox("r2"))
	if text := warning(); text != "1 participant joue dans plusieurs manches à la fois :\nAnna : Solo, Duos" {
		t.Errorf("with Solo and Duos it warns %q", text)
	}
	l.click(tickBox("r3"))
	if text := warning(); text != "5 participants jouent dans plusieurs manches à la fois :\nAnna : Solo, Duos\nAli : Solo, Équipes\nBéa : Solo, Équipes\net 2 autres" {
		t.Errorf("with three rounds it warns %q", text)
	}
	if now := l.placeOf(startButton); now != at {
		t.Errorf("the start button moved from %s to %s", at, now)
	}
	l.click(tickBox("r2"))
	if text := warning(); !strings.HasPrefix(text, "4 participants") || !strings.HasSuffix(text, "Dora : Solo, Équipes") {
		t.Errorf("with Solo and Équipes it warns %q", text)
	}
	l.click(tickBox("r3"))
	if text := warning(); text != "" {
		t.Errorf("unticked, it still warns %q", text)
	}
	l.do(chromedp.KeyEvent(kb.Escape))

	record(t, deps, contest.RoundStarted{RoundID: "r1"}, contest.RoundStarted{RoundID: "r3"}, contest.RoundStarted{RoundID: "r4"})
	l.waitFor(`document.querySelectorAll(".stage-running").length === 3 && !document.querySelector("[data-start-several]").checkVisibility()`)
	l.click(`[data-start-round="r2"]`)
	l.waitFor(startDialogOpen)
	if text := warning(); text != "2 participants jouent dans plusieurs manches à la fois :\nAnna : Solo (en cours), Duos\nZoé : Duos, Enfants (en cours)" {
		t.Errorf("starting Duos alone it warns %q", text)
	}
	l.click(startButton)
	l.waitForStarted(deps, "r1 r2 r3 r4")
}

func TestTheCardsElapsedTimeAndTimeLeftAddUpToTheLimit(t *testing.T) {
	deps := newFastDeps(t)
	waitingRounds(t, deps, "Solo")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	l := openRoundsView(t, deps, "/")
	sums := eval[[]float64](l.browserPage, `(async () => {
		const seconds = (text) => text.split(":").reduce((sum, n) => sum * 60 + Number(n), 0);
		const sums = new Set();
		for (let i = 0; i < 30; i++) {
			sums.add(seconds(document.querySelector("[data-clock]").textContent) + seconds(document.querySelector(".round-stage").textContent.match(/^[\d:]+/)[0]));
			await new Promise((done) => setTimeout(done, 100));
		}
		return [...sums];
	})()`)
	if !slices.Equal(sums, []float64{5400}) {
		t.Errorf("elapsed and left add up to %v s, want 5400", sums)
	}
}

func TestAListTooLongForTheScreenIsCutInTheMiddleOfARowWithTheStartInReach(t *testing.T) {
	deps := newDeps(t)
	waitingRounds(t, deps, "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L")
	l := openRoundsView(t, deps, "/?lang=fr")
	for _, opener := range []string{severalLink, `[data-start-round="r1"]`} {
		l.click(opener)
		l.waitFor(startDialogOpen)
		if by := l.coveredBy(startButton); by != "" {
			t.Errorf("%s: the start button is hidden by %s", opener, by)
		}
		cut := eval[float64](l.browserPage, `(() => {
			const bottom = document.querySelector(".picks").getBoundingClientRect().bottom;
			const row = [...document.querySelectorAll(".picks [data-row]")].map((e) => e.getBoundingClientRect()).find((r) => r.bottom > bottom);
			return row ? (bottom - row.top) / row.height : -1;
		})()`)
		if cut < 0.4 || cut > 0.6 {
			t.Errorf("%s: the last row in view shows %.2f of its height", opener, cut)
		}
		l.do(chromedp.KeyEvent(kb.Escape))
		l.waitFor(`!` + startDialogOpen)
	}
}
