package server_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func TestBigScreenShowsANewFinishWithoutAReload(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	p.do(chromedp.Navigate(base+"/screen/?rankings=1"), chromedp.WaitVisible(".screen-ranking"))
	p.run(`window.notReloaded = true`)
	start := deps.Contests.Current().State().Rounds[0].Start()
	record(t, deps, contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: start.Add(20 * time.Minute), Judge: "j1"})

	p.waitFor(`document.getElementById("screen-ranking").textContent.includes("Zoé")`)
	if !eval[bool](p, `window.notReloaded === true`) {
		t.Error("the page was reloaded")
	}
}

func TestBigScreenKeepsTheChoicesAcrossRefreshesAndReloads(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	const shown = `[...document.querySelectorAll("#screen-ranking h2")].map((name) => name.textContent).join()`
	const on = `[...document.querySelectorAll("#screen-strip [aria-current]")].map((link) => link.textContent).join()`
	choose := func(choice, wantOn, wantShown string) {
		t.Helper()
		p.click(`#screen-strip a[title="` + choice + `"]`)
		p.waitFor(fmt.Sprintf(`document.readyState === "complete" && %s === %q && %s === %q`, on, wantOn, shown, wantShown))
	}
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))
	choose("Duo", "Duo", "Duo")
	choose("Solo", "Solo,Duo", "Solo,Duo")
	choose("Rankings of running rounds", "Solo,Duo,Rankings of running rounds", "Solo,Duo")
	p.do(chromedp.Reload(), chromedp.WaitVisible(".clock"))
	p.run(`window.notReloaded = true`)
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	p.waitFor(`document.querySelectorAll(".clock").length === 2`)
	if !eval[bool](p, `window.notReloaded === true && `+on+` === "Solo,Duo,Rankings of running rounds"`) {
		t.Error("the screen was reloaded or lost its choices")
	}
	choose("Solo", "Duo,Rankings of running rounds", "Duo")
	choose("Rankings of running rounds", "Duo", "Duo")
	choose("All", "All", "Solo,Duo")
}

func TestBigScreenStripWorksByKeyboardAcrossRefreshes(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	const focused = `document.activeElement.textContent`
	countRefreshes := func() {
		p.run(`window.refreshes = 0; document.getElementById("screen-ranking").addEventListener("refreshed", () => window.refreshes++)`)
	}
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))
	countRefreshes()
	p.do(chromedp.KeyEvent(kb.Tab), chromedp.KeyEvent(kb.Tab))
	if got := eval[string](p, focused); got != "Solo" {
		t.Fatalf("the second Tab is on %q", got)
	}
	p.run(`window.refreshes = 0`)
	p.waitFor(`window.refreshes >= 2`)
	if got := eval[string](p, focused); got != "Solo" {
		t.Errorf("after refreshes the focus is on %q", got)
	}

	setup := contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}, Rounds: []contest.RoundSetup{
		{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400}, {ID: "r2", Name: "Pairs", PieceTotal: 1000, TimeLimitSeconds: 7200},
	}}
	if _, err := deps.Contests.Current().ChangeSetup(func(old contest.Setup) (contest.Setup, error) {
		old.Rounds = setup.Rounds
		return old, nil
	}); err != nil {
		t.Fatal(err)
	}
	p.waitFor(`document.getElementById("screen-strip").textContent.includes("Pairs")`)
	if got := eval[string](p, focused); got != "Solo" {
		t.Errorf("once a round is renamed the focus is on %q", got)
	}

	p.do(chromedp.KeyEvent(kb.Enter))
	p.waitFor(`location.search.includes("round=r1") && document.readyState === "complete" && ` + focused + ` === "Solo"`)
	p.do(chromedp.KeyEvent(kb.Tab), chromedp.KeyEvent(kb.Enter))
	p.waitFor(`location.search.includes("round=r1&round=r2") && document.readyState === "complete" && ` + focused + ` === "Pairs"`)
}

func TestBigScreenTurnsToTheRankingWhenTheTimeLimitIsReached(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 720)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))
	p.run(`window.notReloaded = true; window.realFetch = fetch; window.fetch = () => Promise.reject(new Error("offline"))`)
	time.Sleep(300 * time.Millisecond)
	p.run(`document.querySelector(".clock").dataset.limitEndMs = Date.now() + 1500`)
	p.waitFor(`document.querySelector(".clock").textContent === "0:00:01"`)
	p.waitFor(`document.querySelector(".clock").textContent === "Time limit reached (1:30:00)"`)

	record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-90 * time.Minute)})
	p.run(`window.fetch = window.realFetch`)
	p.waitFor(`document.querySelector(".clock") === null && document.querySelector(".screen-over")?.textContent === "Over" && document.querySelector(".screen-ranking").textContent.includes("Paul")`)
	if !eval[bool](p, `window.notReloaded === true`) {
		t.Error("the page was reloaded")
	}
}

func TestBigScreenRankingStaysWholeWhenItsTimeLimitIsReached(t *testing.T) {
	deps := newFastDeps(t)
	roundsOnScreen(t, deps, 0, 5, 24)
	record(t, deps, contest.RoundStartCorrected{RoundID: "r0", StartedAt: time.Now().Add(-time.Hour)})
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 720)
	p.do(chromedp.Navigate(base+"/screen/?lang=fr&rankings=1"), chromedp.WaitVisible(".clock"))
	p.run(`window.fetch = () => Promise.reject(new Error("offline"))`)
	time.Sleep(300 * time.Millisecond)
	p.run(`document.querySelector(".clock").dataset.limitEndMs = Date.now()`)
	p.waitFor(`document.querySelector(".clock").textContent === "Terminée"`)
	if got := eval[string](p, layoutProblems); got != "5 cards; " {
		t.Error(got)
	}
}

// roundsOnScreen starts the rounds; the over ones have the teams given, each with a finish.
func roundsOnScreen(t *testing.T, deps server.Deps, running, over, teams int) {
	t.Helper()
	setup := contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}}
	for i := range running + over {
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{
			ID: fmt.Sprintf("r%d", i), Name: fmt.Sprintf("%d. Qualifications individuelles du samedi matin", i), PieceTotal: 500, TimeLimitSeconds: 5400,
		})
	}
	apptest.SetSetup(t, deps, setup)
	for i, round := range setup.Rounds {
		record(t, deps, contest.RoundStarted{RoundID: round.ID})
		if i < running {
			continue
		}
		start := time.Now().Add(-2 * time.Hour)
		record(t, deps, contest.RoundStartCorrected{RoundID: round.ID, StartedAt: start})
		for n := range teams {
			number := (i+1)*100 + n
			addTeam(t, deps, number, round.ID, fmt.Sprintf("Player %d with quite a long name", number))
			record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", number), Number: number, TapTime: start.Add(time.Duration(10+n) * time.Minute), Judge: "j1"})
		}
	}
}

// layoutProblems checks what holds whatever the cards show, then gives the cards' number.
const layoutProblems = `(() => {
	const problems = [];
	const root = document.documentElement;
	if (root.scrollHeight > innerHeight || root.scrollWidth > innerWidth) problems.push("the page scrolls");
	const strip = document.getElementById("screen-strip").getBoundingClientRect();
	if (Math.abs(strip.bottom - innerHeight) > 1) problems.push("the strip ends at " + strip.bottom);
	const cards = [...document.querySelectorAll(".screen-card")];
	const gap = parseFloat(getComputedStyle(document.querySelector(".screen-cards")).columnGap);
	const place = (card) => {
		const box = card.getBoundingClientRect();
		const [across, down] = ["--width", "--height"].map((name) => Number(card.style.getPropertyValue(name)));
		return { width: (box.width + gap) / across - gap, height: (box.height + gap) / down - gap };
	};
	const first = place(cards[0]);
	for (const card of cards) {
		const box = card.getBoundingClientRect();
		const name = card.querySelector("h2").textContent;
		if (box.top < 0 || box.bottom > strip.top + 1) problems.push(name + " is under the strip or out of the window");
		const size = place(card);
		if (Math.abs(size.width - first.width) > 1 || Math.abs(size.height - first.height) > 1) problems.push(name + " is not sized for its rounds");
		for (const part of card.querySelectorAll("h2, p, li:not([hidden])")) {
			const range = document.createRange();
			range.selectNodeContents(part);
			const text = part.matches("p") ? range.getBoundingClientRect() : part.getBoundingClientRect();
			if (text.left < box.left || text.right > box.right || text.top < box.top || text.bottom > box.bottom) problems.push(part.textContent.trim() + " is cut");
		}
		const clock = card.querySelector(".clock")?.getBoundingClientRect();
		const ranked = card.matches(".with-ranking");
		if (clock && !ranked && clock.width < box.width * 0.6 && clock.height < box.height * 0.4) problems.push(name + " has a small countdown");
		if (!ranked) {
			for (const h2 of card.querySelectorAll("h2")) if (h2.scrollHeight > h2.clientHeight + 1) problems.push(h2.textContent + " is shortened");
		}
		for (const list of card.querySelectorAll(".screen-ranking")) {
			const inner = list.getBoundingClientRect();
			const teams = [...list.querySelectorAll("li:not(.screen-more)")];
			const shown = teams.filter((team) => !team.hidden);
			const more = list.querySelector(".screen-more");
			if (shown.length < 2) problems.push(name + " shows " + shown.length + " teams");
			if (shown.some((team, i) => team !== teams[i])) problems.push(name + " does not show its leaders");
			const left = teams.length - shown.length;
			const said = left === 0 ? "" : left === 1 ? "+ 1 autre équipe" : "+ " + left + " autres équipes";
			if ((more.hidden ? "" : more.textContent) !== said) problems.push(name + " says " + more.textContent + ", want " + said);
			for (const row of list.querySelectorAll("li:not([hidden])")) {
				const r = row.getBoundingClientRect();
				if (r.bottom > inner.bottom + 0.5 || r.right > inner.right + 0.5) problems.push(row.textContent.trim() + " is cut by its ranking");
			}
		}
	}
	return cards.length + " cards; " + problems.join("; ");
})()`

// startTogether gives the first rounds one start, an hour ago, and teams with a finish each.
func startTogether(t *testing.T, deps server.Deps, rounds, teams int) {
	t.Helper()
	start := time.Now().Add(-time.Hour)
	for i := range rounds {
		id := fmt.Sprintf("r%d", i)
		record(t, deps, contest.RoundStartCorrected{RoundID: id, StartedAt: start})
		for n := range teams {
			number := (i+1)*100 + n
			addTeam(t, deps, number, id, fmt.Sprintf("Player %d with quite a long name", number))
			record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", number), Number: number, TapTime: start.Add(time.Duration(10+n) * time.Minute), Judge: "j1"})
		}
	}
}

func TestBigScreenCardsFitWithoutScrolling(t *testing.T) {
	for _, c := range []struct{ together, running, over, teams int }{
		{0, 1, 0, 0}, {0, 2, 0, 0}, {0, 3, 0, 0}, {0, 4, 0, 0}, {0, 6, 0, 0},
		{0, 0, 1, 60}, {0, 1, 1, 5}, {0, 2, 3, 24}, {0, 3, 6, 12},
		{2, 2, 0, 12}, {2, 3, 1, 12}, {3, 3, 0, 12}, {3, 4, 1, 12}, {4, 4, 0, 12}, {6, 6, 0, 12}, {5, 6, 2, 12},
	} {
		deps := newFastDeps(t)
		roundsOnScreen(t, deps, c.running, c.over, c.teams)
		startTogether(t, deps, c.together, c.teams)
		base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
		for _, size := range []struct{ width, height int64 }{{1920, 1080}, {1280, 720}, {1024, 768}} {
			t.Run(fmt.Sprintf("%d running, %d of them together, %d over with %d teams at %dx%d", c.running, c.together, c.over, c.teams, size.width, size.height), func(t *testing.T) {
				p := openPage(t, size.width, size.height)
				want := fmt.Sprintf("%d cards; ", c.running+c.over-max(c.together-1, 0))
				for _, query := range []string{"?lang=fr", "?lang=fr&rankings=1"} {
					p.do(chromedp.Navigate(base+"/screen/"+query), chromedp.WaitVisible(".screen-card"))
					p.waitFor(`document.readyState === "complete"`)
					if got := eval[string](p, layoutProblems); got != want {
						t.Errorf("%s: %s", query, got)
					}
				}
			})
		}
	}
}

func TestBigScreenFitsTheRankingsAgainWhenTheWindowChanges(t *testing.T) {
	deps := newFastDeps(t)
	roundsOnScreen(t, deps, 0, 1, 60)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	const teamsShown = `document.querySelectorAll(".screen-ranking li:not([hidden], .screen-more)").length`
	p.do(chromedp.Navigate(base+"/screen/?lang=fr"), chromedp.WaitVisible(".screen-more"))
	p.run(`window.fetch = () => Promise.reject(new Error("offline"))`)
	before := eval[int](p, teamsShown)
	p.do(chromedp.EmulateViewport(1920, 500))
	p.waitFor(fmt.Sprintf(`%s < %d`, teamsShown, before))
	if got := eval[string](p, layoutProblems); got != "1 cards; " {
		t.Error(got)
	}
}

func TestBigScreenCardKeepsItsPlaceWhenItsRoundIsOver(t *testing.T) {
	deps := newFastDeps(t)
	roundsOnScreen(t, deps, 3, 1, 5)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 720)
	const places = `[...document.querySelectorAll(".screen-card")].map((card) => {
		const box = card.getBoundingClientRect();
		return card.querySelector("h2").textContent + " " + [box.x, box.y, box.width, box.height].map(Math.round);
	}).join("; ")`
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))
	before := eval[string](p, places)
	record(t, deps, contest.RoundStartCorrected{RoundID: "r0", StartedAt: time.Now().Add(-2 * time.Hour)})
	p.waitFor(`document.querySelectorAll(".screen-card.over").length === 2`)
	if after := eval[string](p, places); after != before {
		t.Errorf("the cards went from %s to %s", before, after)
	}
}

func TestBigScreenRoundsKeepTheirPlacesWhenTheirSharedCountdownEnds(t *testing.T) {
	deps := newFastDeps(t)
	roundsOnScreen(t, deps, 4, 1, 5)
	startTogether(t, deps, 3, 5)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 720)
	const otherCards = `[...document.querySelectorAll(".screen-card")].slice(-2).map((card) => {
		const box = card.getBoundingClientRect();
		return card.querySelector("h2").textContent + " " + [box.x, box.y, box.width, box.height].map(Math.round);
	}).join("; ")`
	const columnOfEachRound = `[...document.querySelectorAll(".screen-round")].map((round) => {
		const box = round.getBoundingClientRect();
		return round.querySelector("h2").textContent + " " + Math.floor((box.x + box.width / 2) / (innerWidth / 3));
	}).join("; ")`
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))
	if clocks := eval[int](p, `document.querySelectorAll(".clock").length`); clocks != 2 {
		t.Errorf("%d clocks, want one for the 3 rounds together and one for the other", clocks)
	}
	cardsBefore, columnsBefore := eval[string](p, otherCards), eval[string](p, columnOfEachRound)
	over := time.Now().Add(-2 * time.Hour)
	for _, id := range []string{"r0", "r1", "r2"} {
		record(t, deps, contest.RoundStartCorrected{RoundID: id, StartedAt: over})
	}
	p.waitFor(`document.querySelectorAll(".screen-card.over").length === 4`)
	if after := eval[string](p, otherCards); after != cardsBefore {
		t.Errorf("the other cards went from %s to %s", cardsBefore, after)
	}
	if after := eval[string](p, columnOfEachRound); after != columnsBefore {
		t.Errorf("the rounds went from columns %s to %s", columnsBefore, after)
	}
}

func TestBigScreenChoicesAreAStripUnderTheCards(t *testing.T) {
	deps := newFastDeps(t)
	roundsOnScreen(t, deps, 9, 1, 30)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)

	const stripProblems = `(() => {
		const strip = document.querySelector(".screen-choices");
		const box = strip.getBoundingClientRect();
		const problems = [];
		if (box.left > 0 || box.right < document.documentElement.clientWidth) problems.push("it goes from " + box.left + " to " + box.right);
		if (Math.abs(box.bottom - innerHeight) > 1) problems.push("its bottom is at " + box.bottom + " of " + innerHeight);
		if (box.height > innerHeight / 4) problems.push("it is " + box.height + " px tall");
		for (const link of strip.querySelectorAll("a")) {
			const r = link.getBoundingClientRect();
			if (r.height < 44) problems.push(link.textContent + " is " + r.height + " px tall");
			if (!link.contains(document.elementFromPoint((r.left + r.right) / 2, (r.top + r.bottom) / 2))) problems.push(link.textContent + " is out of reach");
		}
		return problems.join("; ");
	})()`
	for _, size := range []struct{ width, height int64 }{{1920, 1080}, {1280, 720}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			p := openPage(t, size.width, size.height)
			for _, query := range []string{"?round=r1", "?round=r9", ""} {
				p.do(chromedp.Navigate(base+"/screen/"+query), chromedp.WaitVisible(".screen-choices"))
				if problems := eval[string](p, stripProblems); problems != "" {
					t.Errorf("%q: %s", query, problems)
				}
			}
		})
	}
}

type clockSample struct {
	Clock       string `json:"clock"`
	LaptopNowMS string `json:"laptopNowMs"`
}

func TestBigScreenClockTicksAndNeverJumpsOnARefresh(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock"))

	read := `({clock: document.querySelector(".clock").textContent, laptopNowMs: document.querySelector("[data-laptop-now-ms]").dataset.laptopNowMs})`
	var samples []clockSample
	began := time.Now()
	for time.Since(began) < 1600*time.Millisecond {
		samples = append(samples, eval[clockSample](p, read))
		time.Sleep(150 * time.Millisecond)
	}
	took := time.Since(began)

	renders := map[string]bool{}
	var seconds []int
	for _, s := range samples {
		renders[s.LaptopNowMS] = true
		var h, m, sec int
		if _, err := fmt.Sscanf(s.Clock, "%d:%d:%d", &h, &m, &sec); err != nil {
			t.Fatalf("clock %q: %v", s.Clock, err)
		}
		seconds = append(seconds, h*3600+m*60+sec)
	}
	if len(renders) < 3 {
		t.Fatalf("the ranking was rendered %d times in %s, want the page and at least two refreshes", len(renders), took)
	}
	for i := 1; i < len(seconds); i++ {
		if step := seconds[i-1] - seconds[i]; step < 0 || step > 1 {
			t.Errorf("clock went from %s to %s", samples[i-1].Clock, samples[i].Clock)
		}
	}
	// The samples span more than a second, so the clock ticked at least once.
	if advanced := seconds[0] - seconds[len(seconds)-1]; advanced < 1 || advanced > int(took.Seconds())+1 {
		t.Errorf("clock advanced %d s in %s", advanced, took)
	}
}
