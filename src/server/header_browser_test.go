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

type headerBox struct {
	Height       float64
	Rows         int
	Overflows    bool
	CutLinks     []string
	StatusWidth  float64
	StatusHeight float64
	Status       string
}

const measureHeader = `(() => {
	const header = document.querySelector(".app-header");
	const middles = new Set([...header.children].map((e) => { const r = e.getBoundingClientRect(); return Math.round(r.top + r.height / 2); }));
	const status = document.getElementById("app-status").getBoundingClientRect();
	return {
		height: header.getBoundingClientRect().height,
		rows: middles.size,
		overflows: header.scrollWidth > header.clientWidth || document.documentElement.scrollWidth > window.innerWidth,
		cutLinks: [...header.querySelectorAll(".app-views a, .app-langs a")].filter((a) => a.scrollWidth > a.clientWidth).map((a) => a.textContent),
		statusWidth: status.width,
		statusHeight: status.height,
		status: document.getElementById("app-status").textContent,
	};
})()`

func TestHeaderKeepsOneRowAndItsStatusKeepsItsSize(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	setup := deps.Store.Setup()
	setup.Contest.Name = "Championnat romand de puzzle par équipes et en solo, édition de printemps 2027"
	apptest.SetSetup(t, deps, setup)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 60*time.Second)

	measure := func(width int, lang string) headerBox {
		t.Helper()
		err := chromedp.Do(ctx, chromedp.EmulateViewport(int64(width), 800), chromedp.Navigate(base+"/?lang="+lang), chromedp.WaitVisible(".app-header"))
		if err != nil {
			t.Fatal(err)
		}
		box, err := chromedp.Run(ctx, chromedp.Evaluate[headerBox](measureHeader))
		if err != nil {
			t.Fatal(err)
		}
		return box
	}
	check := func(name string, box headerBox) {
		t.Helper()
		if box.Rows != 1 || box.Overflows || len(box.CutLinks) > 0 || box.Height > 57 {
			t.Errorf("%s: the header is not one row of 3.5rem: %+v", name, box)
		}
	}

	calm := map[string]headerBox{}
	for _, width := range []int{1024, 1600} {
		for _, lang := range []string{"fr", "en"} {
			box := measure(width, lang)
			check(fmt.Sprint(lang, " calm at ", width), box)
			calm[lang+fmt.Sprint(width)] = box
		}
	}

	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Jean-Baptiste Delacroix-Montandon", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), ClockGapMS: 4500, Judge: "j1"},
	)
	for _, width := range []int{1024, 1600} {
		for _, lang := range []string{"fr", "en"} {
			box := measure(width, lang)
			check(fmt.Sprint(lang, " with a flag and a clock off at ", width), box)
			before := calm[lang+fmt.Sprint(width)]
			if box.StatusWidth != before.StatusWidth || box.StatusHeight != before.StatusHeight {
				t.Errorf("%s at %d px: the status went from %vx%v to %vx%v", lang, width, before.StatusWidth, before.StatusHeight, box.StatusWidth, box.StatusHeight)
			}
		}
	}

	record(t, deps, contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(101 * time.Minute), Judge: "j1"})
	refreshed := `document.getElementById("app-status").textContent.includes("To do: 2")`
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](refreshed, chromedp.WithPollingInterval(100*time.Millisecond), chromedp.WithPollingTimeout(5*time.Second))); err != nil {
		t.Fatalf("the status did not refresh: %v", err)
	}
	box, err := chromedp.Run(ctx, chromedp.Evaluate[headerBox](measureHeader))
	if err != nil {
		t.Fatal(err)
	}
	check("en refreshed", box)
}
