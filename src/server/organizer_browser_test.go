package server_test

import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func TestLivePartsRefreshButNeverUnderTheOrganizerTypingInAFlagForm(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"},
	)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 30*time.Second)
	if err := chromedp.Do(ctx, chromedp.Navigate(base+"/"), chromedp.WaitVisible("#flags summary")); err != nil {
		t.Fatal(err)
	}
	typing := `(() => { const d = document.querySelector("#flags details"); d.open = true; d.querySelector("input[name=note]").value = "half typed"; return true })()`
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](typing)); err != nil {
		t.Fatal(err)
	}
	record(t, deps, contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(10 * time.Minute), Judge: "j1"})

	activityShows := `document.getElementById("activity").textContent.includes("Finish, number 2")`
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](activityShows, chromedp.WithPollingInterval(100*time.Millisecond), chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("the activity did not refresh: %v", err)
	}
	kept := `document.querySelector("#flags details").open && document.querySelector("#flags input[name=note]").value === "half typed"`
	if ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](kept)); err != nil || !ok {
		t.Errorf("the flag form lost what was typed (%v)", err)
	}

}
