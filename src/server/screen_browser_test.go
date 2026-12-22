package server_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func TestBigScreenShowsANewFinishWithoutAReload(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".screen-table"))
	p.run(`window.notReloaded = true`)
	start := deps.Contests.Current().State().Rounds[0].Start()
	record(t, deps, contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: start.Add(20 * time.Minute), Judge: "j1"})

	p.waitFor(`document.getElementById("screen-ranking").textContent.includes("Zoé")`)
	if !eval[bool](p, `window.notReloaded === true`) {
		t.Error("the page was reloaded")
	}
}

func TestBigScreenKeepsThePickedRoundAcrossRefreshes(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".screen-table"))
	p.do(chromedp.Click(`.screen-choices a[href*="round=r2"]`), chromedp.WaitVisible(`.screen-round-name[title="Duo"]`))
	p.run(`window.notReloaded = true`)
	record(t, deps, contest.RoundStarted{RoundID: "r2"})

	p.waitFor(`document.querySelector("#screen-ranking .clock") !== null`)
	if !eval[bool](p, `window.notReloaded === true && !document.getElementById("screen-ranking").textContent.includes("Anna")`) {
		t.Error("the screen was reloaded or left Duo")
	}
}

func TestBigScreenRoundPickerIsAStripUnderTheResults(t *testing.T) {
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

			p.do(chromedp.Navigate(base+"/screen/?round=r0"), chromedp.WaitVisible(".screen-table"))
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
		if step := seconds[i] - seconds[i-1]; step < 0 || step > 1 {
			t.Errorf("clock went from %s to %s", samples[i-1].Clock, samples[i].Clock)
		}
	}
	// The samples span more than a second, so the clock ticked at least once.
	if advanced := seconds[len(seconds)-1] - seconds[0]; advanced < 1 || advanced > int(took.Seconds())+1 {
		t.Errorf("clock advanced %d s in %s", advanced, took)
	}
}
