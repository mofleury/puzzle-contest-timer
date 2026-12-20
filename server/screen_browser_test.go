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
	deps := newDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 30*time.Second)

	err := chromedp.Do(ctx,
		chromedp.Navigate(base+"/screen/"),
		chromedp.WaitVisible(".screen-table"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`window.notReloaded = true`)); err != nil {
		t.Fatal(err)
	}
	start := deps.Store.State().Rounds[0].Start()
	record(t, deps, contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: start.Add(20 * time.Minute), Judge: "j1"})

	shown := `document.getElementById("screen-ranking").textContent.includes("Zoé")`
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](shown, chromedp.WithPollingInterval(100*time.Millisecond), chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("the new finish did not show: %v", err)
	}
	if notReloaded, err := chromedp.Run(ctx, chromedp.Evaluate[bool](`window.notReloaded === true`)); err != nil || !notReloaded {
		t.Errorf("the page was reloaded (%v)", err)
	}
}

type clockSample struct {
	Clock       string `json:"clock"`
	LaptopNowMS string `json:"laptopNowMs"`
}

func TestBigScreenClockTicksAndNeverJumpsOnARefresh(t *testing.T) {
	deps := newDeps(t)
	runningContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 30*time.Second)
	if err := chromedp.Do(ctx, chromedp.Navigate(base+"/screen/"), chromedp.WaitVisible(".clock")); err != nil {
		t.Fatal(err)
	}

	read := `({clock: document.querySelector(".clock").textContent, laptopNowMs: document.querySelector("[data-laptop-now-ms]").dataset.laptopNowMs})`
	var samples []clockSample
	began := time.Now()
	for time.Since(began) < 5500*time.Millisecond {
		sample, err := chromedp.Run(ctx, chromedp.Evaluate[clockSample](read))
		if err != nil {
			t.Fatal(err)
		}
		samples = append(samples, sample)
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
	if advanced := seconds[len(seconds)-1] - seconds[0]; advanced < int(took.Seconds())-1 || advanced > int(took.Seconds())+1 {
		t.Errorf("clock advanced %d s in %s", advanced, took)
	}
}
