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

func TestBigScreenRoundPickerStaysInViewOverALongRanking(t *testing.T) {
	deps := newFastDeps(t)
	runningContest(t, deps)
	start := deps.Contests.Current().State().Rounds[0].Start()
	for number := 10; number < 40; number++ {
		addTeam(t, deps, number, "r1", fmt.Sprintf("Player %d", number))
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprintf("f%d", number), Number: number, TapTime: start.Add(time.Duration(number) * time.Minute), Judge: "j1"})
	}
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1920, 1080)
	p.do(chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".screen-choices"))

	inView := `(() => { const r = document.querySelector(".screen-choices").getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight; })()`
	if !eval[bool](p, `document.documentElement.scrollHeight > innerHeight`) {
		t.Fatal("the ranking fits the screen, the test proves nothing")
	}
	if !eval[bool](p, inView) {
		t.Error("the round picker is off screen at the top of a long ranking")
	}
	p.run(`scrollTo(0, document.documentElement.scrollHeight)`)
	if !eval[bool](p, inView) {
		t.Error("the round picker is off screen at the end of a long ranking")
	}
	lastRowClear := `document.querySelector(".screen-table tr:last-child").getBoundingClientRect().bottom <= document.querySelector(".screen-choices").getBoundingClientRect().top`
	if !eval[bool](p, lastRowClear) {
		t.Error("the round picker covers the last row when scrolled to the end")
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
