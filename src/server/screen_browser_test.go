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
	p.do(chromedp.Navigate(base+"/screen/?rankings=1"), chromedp.WaitVisible(".screen-table"))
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
	choose("Rankings of running rounds", "Solo,Duo,Rankings of running rounds", "Solo,Duo,Solo")
	p.do(chromedp.Reload(), chromedp.WaitVisible(".clock"))
	p.run(`window.notReloaded = true`)
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	p.waitFor(shown + ` === "Solo,Duo,Solo,Duo"`)
	if !eval[bool](p, `window.notReloaded === true && `+on+` === "Solo,Duo,Rankings of running rounds"`) {
		t.Error("the screen was reloaded or lost its choices")
	}
	choose("Solo", "Duo,Rankings of running rounds", "Duo,Duo")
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
	p.waitFor(`document.querySelector(".clock") === null && document.querySelector(".screen-limit")?.textContent === "Time limit reached (1:30:00)" && document.querySelector(".screen-table").textContent.includes("Paul")`)
	if !eval[bool](p, `window.notReloaded === true`) {
		t.Error("the page was reloaded")
	}
}

func TestBigScreenShowsUpToSixCountdownsWholeAndLargeWithoutScrolling(t *testing.T) {
	const problems = `(() => {
		const problems = [];
		if (document.documentElement.scrollHeight > innerHeight) problems.push("the page scrolls");
		const bottom = document.getElementById("screen-strip").getBoundingClientRect().top;
		const cards = [...document.querySelectorAll(".screen-countdown")];
		for (const card of cards) {
			const box = card.getBoundingClientRect();
			if (box.top < 0 || box.bottom > bottom + 1) problems.push("a card is under the strip or out of the window");
			for (const part of card.children) {
				const range = document.createRange();
				range.selectNodeContents(part);
				const text = range.getBoundingClientRect();
				if (text.left < box.left || text.right > box.right || part.getBoundingClientRect().top < box.top - 1 || part.getBoundingClientRect().bottom > box.bottom + 1) problems.push(part.textContent + " is cut");
			}
			const size = (selector) => parseFloat(getComputedStyle(card.querySelector(selector)).fontSize) / innerHeight;
			if (size(".clock") < 0.13) problems.push("a countdown is only " + size(".clock") + " of the height");
			if (size("h2") < 0.035) problems.push("a name is only " + size("h2") + " of the height");
		}
		return cards.length + " countdowns; " + problems.join("; ");
	})()`
	for _, rounds := range []int{1, 2, 3, 4, 5, 6} {
		deps := newFastDeps(t)
		setup := contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}}
		for i := range rounds {
			setup.Rounds = append(setup.Rounds, contest.RoundSetup{
				ID: fmt.Sprintf("r%d", i), Name: fmt.Sprintf("%d. Qualifications individuelles du samedi matin", i), PieceTotal: 500, TimeLimitSeconds: 5400,
			})
		}
		apptest.SetSetup(t, deps, setup)
		for _, round := range setup.Rounds {
			record(t, deps, contest.RoundStarted{RoundID: round.ID})
		}
		base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
		for _, size := range []struct{ width, height int64 }{{1920, 1080}, {1280, 720}, {1024, 768}} {
			t.Run(fmt.Sprintf("%d rounds at %dx%d", rounds, size.width, size.height), func(t *testing.T) {
				p := openPage(t, size.width, size.height)
				p.do(chromedp.Navigate(base+"/screen/?lang=fr"), chromedp.WaitVisible(".clock"))
				if got, want := eval[string](p, problems), fmt.Sprintf("%d countdowns; ", rounds); got != want {
					t.Error(got)
				}
			})
		}
	}
}

func TestBigScreenKeepsTheCountdownsInViewAboveALongRanking(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-2 * time.Hour)}, contest.RoundStarted{RoundID: "r2"})
	start := deps.Contests.Current().State().Rounds[0].Start()
	for number := 10; number < 50; number++ {
		addTeam(t, deps, number, "r1", fmt.Sprintf("Player %d", number))
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", number), Number: number, TapTime: start.Add(time.Duration(number) * time.Minute), Judge: "j1"})
	}
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 720)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".screen-table"))
	const clockOnTop = `(() => {
		const clock = document.querySelector(".clock");
		const box = clock.getBoundingClientRect();
		return document.querySelectorAll(".clock").length === 1 && box.top >= 0 && clock.contains(document.elementFromPoint((box.left + box.right) / 2, (box.top + box.bottom) / 2));
	})()`
	if !eval[bool](p, clockOnTop) {
		t.Error("the countdown is not in view")
	}
	p.run(`scrollTo(0, document.documentElement.scrollHeight)`)
	if eval[float64](p, `scrollY`) == 0 {
		t.Fatal("the ranking fits the screen, the test proves nothing")
	}
	if !eval[bool](p, clockOnTop) {
		t.Error("the countdown leaves with the ranking")
	}
}

func TestBigScreenChoicesAreAStripUnderTheResults(t *testing.T) {
	deps := newFastDeps(t)
	setup := contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}}
	for i := range 10 {
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{
			ID: fmt.Sprintf("r%d", i), Name: fmt.Sprintf("%d. Qualifications individuelles du samedi matin", i), PieceTotal: 500, TimeLimitSeconds: 5400,
		})
	}
	apptest.SetSetup(t, deps, setup)
	record(t, deps, contest.RoundStarted{RoundID: "r0"}, contest.RoundStarted{RoundID: "r1"})
	start := deps.Contests.Current().State().Rounds[0].Start()
	for number := 10; number < 40; number++ {
		addTeam(t, deps, number, "r0", fmt.Sprintf("Player %d", number))
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", number), Number: number, TapTime: start.Add(time.Duration(number) * time.Minute), Judge: "j1"})
	}
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)

	const stripProblems = `(() => {
		const strip = document.querySelector(".screen-choices");
		const box = strip.getBoundingClientRect();
		const problems = [];
		if (box.left > 0 || box.right < document.documentElement.clientWidth) problems.push("results show beside it: " + box.left + " to " + box.right);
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
			check := func(when string) {
				t.Helper()
				if problems := eval[string](p, stripProblems); problems != "" {
					t.Errorf("%s: %s", when, problems)
				}
			}
			p.do(chromedp.Navigate(base+"/screen/?round=r1"), chromedp.WaitVisible(".screen-choices"))
			check("no result")
			if eval[bool](p, `document.documentElement.scrollHeight > innerHeight`) {
				t.Error("a round with no result scrolls")
			}

			p.do(chromedp.Navigate(base+"/screen/?round=r0&rankings=1"), chromedp.WaitVisible(".screen-table"))
			if !eval[bool](p, `document.documentElement.scrollHeight > innerHeight`) {
				t.Fatal("the ranking fits the screen, the test proves nothing")
			}
			check("top of a long ranking")
			p.run(`scrollTo(0, document.documentElement.scrollHeight)`)
			check("end of a long ranking")
			if gap := eval[float64](p, `document.querySelector(".screen-choices").getBoundingClientRect().top - document.querySelector(".screen-table tr:last-child").getBoundingClientRect().bottom`); gap < 0 {
				t.Errorf("the strip covers %.0f px of the last row", -gap)
			}

			p.run(`window.scrolledTo = scrollY; window.refreshes = 0; document.getElementById("screen-ranking").addEventListener("refreshed", () => window.refreshes++)`)
			p.waitFor(`window.refreshes >= 2`)
			if moved := eval[float64](p, `scrollY - window.scrolledTo`); moved != 0 {
				t.Errorf("a refresh scrolled the ranking by %.0f px", moved)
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
