package server_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// cramped lists the cells narrower than 3rem or holding a word wider than their content box, and the log
// rows taller than two lines; the Detail cells of the log list may be cut with "...", not wrapped.
const cramped = `(() => {
	const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
	const probe = document.createElement("span");
	probe.style.cssText = "position:absolute;visibility:hidden;white-space:nowrap";
	document.body.append(probe);
	const problems = [];
	for (const cell of document.querySelectorAll(".log-table th, .log-table td, .history-table th, .history-table td")) {
		const style = getComputedStyle(cell);
		const box = cell.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
		const label = cell.closest("table").className + " " + cell.textContent.trim().slice(0, 20);
		if (cell.getBoundingClientRect().width < 3 * rem) problems.push("narrow: " + label + " " + cell.getBoundingClientRect().width);
		probe.style.font = style.font;
		const nowrap = style.whiteSpace === "nowrap";
		for (const word of cell.textContent.split(/\s+/)) {
			probe.textContent = word;
			if (!nowrap && probe.getBoundingClientRect().width > box + 1) problems.push("word broken: " + label + " " + word);
		}
	}
	for (const row of document.querySelectorAll(".log-table tbody tr")) {
		if (row.getBoundingClientRect().height > 2.5 * rem) problems.push("tall row: " + row.getBoundingClientRect().height);
		const tops = [...row.children].filter((c) => c.textContent.trim()).map((c) => { const r = document.createRange(); r.selectNodeContents(c); return Math.round(r.getBoundingClientRect().top); });
		if (new Set(tops).size > 1) problems.push("cells not top aligned: " + tops);
	}
	return problems.join("; ");
})()`

func TestLogListAndDetailTablesStayReadableAt1024And1600InFrench(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 60*time.Second)
	for _, width := range []int64{1024, 1600} {
		err := chromedp.Do(ctx, chromedp.EmulateViewport(width, 900), chromedp.Navigate(base+"/log?lang=fr&round=r1"), chromedp.WaitVisible(".log-table"))
		if err != nil {
			t.Fatal(err)
		}
		measure := func(what string) {
			t.Helper()
			problems, err := chromedp.Run(ctx, chromedp.Evaluate[string](cramped))
			if err != nil {
				t.Fatal(err)
			}
			if problems != "" {
				t.Errorf("%d px, %s: %s", width, what, problems)
			}
		}
		measure("list")
		detail, err := chromedp.Run(ctx, chromedp.Evaluate[float64](`(() => { const c = document.querySelector(".log-table tbody tr td:last-child"); return c.getBoundingClientRect().width; })()`))
		if err != nil {
			t.Fatal(err)
		}
		if detail < 120 {
			t.Errorf("%d px: the Detail column is %.0f px wide", width, detail)
		}
		page, err := chromedp.Run(ctx, chromedp.Evaluate[float64](`document.querySelector(".log-page").getBoundingClientRect().width`))
		if err != nil {
			t.Fatal(err)
		}
		if width == 1600 && page < 1500 {
			t.Errorf("1600 px: the log page is %.0f px wide", page)
		}
		if err := chromedp.Do(ctx, chromedp.Click(`.log-table tbody tr:nth-child(5) .log-pick`), chromedp.WaitVisible(`.log-detail .history-table`)); err != nil {
			t.Fatal(err)
		}
		measure("detail")
	}
}

func TestTheStatusSlotsShowTheirWholeTextTheTunnelInItsThreeStatesAndBothLanguages(t *testing.T) {
	texts := map[string]map[tunnel.Status]string{
		"fr": {tunnel.Up: "Tunnel : actif", tunnel.Off: "Tunnel : inactif", tunnel.Reconnecting: "Tunnel : reconnexion"},
		"en": {tunnel.Up: "Tunnel: up", tunnel.Off: "Tunnel: off", tunnel.Reconnecting: "Tunnel: reconnecting"},
	}
	for _, status := range []tunnel.Status{tunnel.Up, tunnel.Off, tunnel.Reconnecting} {
		deps := newDeps(t)
		liveContest(t, deps)
		deps.Tunnel.Runner.Start(newFake(t, tunnel.State{Status: status}))
		base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
		ctx := apptest.Browser(t, 40*time.Second)
		for _, width := range []int64{1024, 1600} {
			for lang, byStatus := range texts {
				err := chromedp.Do(ctx, chromedp.EmulateViewport(width, 800), chromedp.Navigate(base+"/?lang="+lang), chromedp.WaitVisible(".status-tunnel"))
				if err != nil {
					t.Fatal(err)
				}
				got, err := chromedp.Run(ctx, chromedp.Evaluate[string](`(() => { const s = document.querySelector(".status-tunnel"); const cut = [...document.querySelectorAll(".status-slot")].filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.textContent); return s.textContent + "|" + (cut.join() || "true"); })()`))
				if err != nil {
					t.Fatal(err)
				}
				if want := byStatus[status] + "|true"; got != want {
					t.Errorf("%s, %s at %d px: got %q, want %q", lang, status, width, got, want)
				}
			}
		}
	}
}

func TestTheAddAFinishPanelPresetsTheTimeToNow(t *testing.T) {
	deps := newDeps(t)
	liveContest(t, deps)
	l := openRoundsView(t, deps, "/")
	l.click(`#todo-missing-r1 [data-toggle]`)
	l.click(`#todo-team-3 [data-open-form="finish"]`)
	got := l.text(`document.querySelector('#todo-team-3 form[data-form="finish"] input[name=time]').value`)
	opened, err := time.ParseInLocation(time.TimeOnly, got, time.Local)
	if err != nil {
		t.Fatalf("the preset time %q is not a time of day", got)
	}
	now := time.Now()
	opened = time.Date(now.Year(), now.Month(), now.Day(), opened.Hour(), opened.Minute(), opened.Second(), 0, now.Location())
	if diff := now.Sub(opened); diff < -time.Second || diff > 30*time.Second {
		t.Errorf("the preset time %s is %s from now", got, fmt.Sprint(diff))
	}
}
