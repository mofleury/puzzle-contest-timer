package server_test

import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const logRows = `document.querySelectorAll(".log-table tbody tr").length`

func TestLogTabFilterAndDetailPanelWorkInTheBrowser(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 30*time.Second)
	run := func(actions ...chromedp.Action[chromedp.Void]) {
		t.Helper()
		if err := chromedp.Do(ctx, actions...); err != nil {
			t.Fatal(err)
		}
	}
	number := func(expression string) float64 {
		t.Helper()
		n, err := chromedp.Run(ctx, chromedp.Evaluate[float64](expression))
		if err != nil {
			t.Fatalf("%s: %v", expression, err)
		}
		return n
	}
	until := func(condition string) {
		t.Helper()
		var err error
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			var holds bool
			if holds, err = chromedp.Run(ctx, chromedp.Evaluate[bool](condition)); err == nil && holds {
				return
			}
		}
		t.Fatalf("still not true: %s (%v)", condition, err)
	}

	run(chromedp.EmulateViewport(1280, 900), chromedp.Navigate(base+"/log"), chromedp.WaitVisible(".log-table"))
	if got := number(logRows); got != 10 {
		t.Fatalf("the first tab has %.0f rows, want the 10 of Solo", got)
	}
	if tall := number(`Math.max(...[...document.querySelectorAll(".log-table tbody tr")].map((r) => r.getBoundingClientRect().height))`); tall > 60 {
		t.Errorf("a row is %.0f px tall, want one line", tall)
	}

	run(chromedp.Click(`.log-tabs a:last-child`), chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:last-child`))
	until(`document.querySelector(".log-table tbody").textContent.includes("Jade")`)
	if got := number(logRows); got < 2 || got == 10 {
		t.Errorf("the No round tab has %.0f rows", got)
	}

	run(chromedp.Click(`.log-tabs a:first-child`), chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:first-child`))
	run(chromedp.Click(`input[name=only]`), chromedp.SendKeys(`input[name=only]`, "2"))
	until(`location.search.includes("only=2") && document.querySelectorAll(".log-table tbody tr").length === 4`)
	focused := `document.activeElement.name === "only" && document.activeElement.value === "2"`
	until(focused)

	until(`(() => { const s = document.querySelector("select[name=kind]"); s.value = "finish_recorded"; s.dispatchEvent(new Event("change", {bubbles: true})); return true; })()`)
	until(`location.search.includes("kind=finish_recorded") && document.querySelectorAll(".log-table tbody tr").length === 1`)

	run(chromedp.Click(`.log-table tbody tr .log-pick`), chromedp.WaitVisible(`.log-detail h3`))
	until(`document.querySelector(".log-detail").textContent.includes("History of: Finish, number 2") && document.querySelector(".log-detail").textContent.includes("Team 2, Paul") && !!document.querySelector(".log-table tr.selected")`)
	if got := number(`document.querySelector(".log-detail").getBoundingClientRect().left - document.querySelector(".log-list").getBoundingClientRect().right`); got < 0 {
		t.Errorf("the detail panel overlaps the list by %.0f px", -got)
	}
}
