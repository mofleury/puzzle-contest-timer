package server_test

import (
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const logRows = `document.querySelectorAll(".log-table tbody tr").length`

func TestLogTabFilterAndDetailPanelWorkInTheBrowser(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 900)

	p.do(chromedp.Navigate(base+"/log"), chromedp.WaitVisible(".log-table"))
	if got := eval[int](p, logRows); got != 10 {
		t.Fatalf("the first tab has %d rows, want the 10 of Solo", got)
	}
	if tall := eval[float64](p, `Math.max(...[...document.querySelectorAll(".log-table tbody tr")].map((r) => r.getBoundingClientRect().height))`); tall > 60 {
		t.Errorf("a row is %.0f px tall, want one line", tall)
	}

	p.do(chromedp.Click(`.log-tabs a:last-child`), chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:last-child`))
	p.waitFor(`document.querySelector(".log-table tbody").textContent.includes("Jade")`)
	if got := eval[int](p, logRows); got < 2 || got == 10 {
		t.Errorf("the No round tab has %d rows", got)
	}

	p.do(chromedp.Click(`.log-tabs a:first-child`), chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:first-child`))
	p.do(chromedp.Click(`input[name=only]`), chromedp.SendKeys(`input[name=only]`, "2"))
	p.waitFor(`location.search.includes("only=2") && document.querySelectorAll(".log-table tbody tr").length === 4`)
	focused := `document.activeElement.name === "only" && document.activeElement.value === "2"`
	p.waitFor(focused)

	p.waitFor(`(() => { const s = document.querySelector("select[name=kind]"); s.value = "finish_recorded"; s.dispatchEvent(new Event("change", {bubbles: true})); return true; })()`)
	p.waitFor(`location.search.includes("kind=finish_recorded") && document.querySelectorAll(".log-table tbody tr").length === 1`)

	p.do(chromedp.Click(`.log-table tbody tr .log-pick`), chromedp.WaitVisible(`.log-detail h3`))
	p.waitFor(`document.querySelector(".log-detail").textContent.includes("History of: Finish, number 2") && document.querySelector(".log-detail").textContent.includes("Team 2, Paul") && !!document.querySelector(".log-table tr.selected")`)
	if got := eval[float64](p, `document.querySelector(".log-detail").getBoundingClientRect().left - document.querySelector(".log-list").getBoundingClientRect().right`); got < 0 {
		t.Errorf("the detail panel overlaps the list by %.0f px", -got)
	}
}
