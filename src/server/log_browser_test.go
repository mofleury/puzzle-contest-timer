package server_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/mofleury/puzzle-contest-timer/contest"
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

	p.click(`.log-tabs a:last-child`)
	p.do(chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:last-child`))
	p.waitFor(`document.querySelector(".log-table tbody").textContent.includes("Jade")`)
	if got := eval[int](p, logRows); got < 2 || got == 10 {
		t.Errorf("the No round tab has %d rows", got)
	}

	p.click(`.log-tabs a:first-child`)
	p.do(chromedp.WaitVisible(`.log-tabs a[aria-current="page"]:first-child`))
	p.click(`input[name=only]`)
	p.do(chromedp.SendKeys(`input[name=only]`, "2"))
	p.waitFor(`location.search.includes("only=2") && document.querySelectorAll(".log-table tbody tr").length === 4`)
	focused := `document.activeElement.name === "only" && document.activeElement.value === "2"`
	p.waitFor(focused)

	p.waitFor(`(() => { const s = document.querySelector("select[name=kind]"); s.value = "finish_recorded"; s.dispatchEvent(new Event("change", {bubbles: true})); return true; })()`)
	p.waitFor(`location.search.includes("kind=finish_recorded") && document.querySelectorAll(".log-table tbody tr").length === 1`)

	p.click(`.log-table tbody tr .log-pick`)
	p.do(chromedp.WaitVisible(`.log-detail h3`))
	p.waitFor(`document.querySelector(".log-detail").textContent.includes("History of: Finish, number 2") && document.querySelector(".log-detail").textContent.includes("Team 2, Paul") && !!document.querySelector(".log-table tr.selected")`)
	if got := eval[float64](p, `document.querySelector(".log-detail").getBoundingClientRect().left - document.querySelector(".log-list").getBoundingClientRect().right`); got < 0 {
		t.Errorf("the detail panel overlaps the list by %.0f px", -got)
	}
}

func TestTypingADuoTeamsNumberOnTheSoloTabOpensTheDuoTab(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 900)

	p.do(chromedp.Navigate(base+"/log?round=r1"), chromedp.WaitVisible(".log-table"))
	p.click(`input[name=only]`)
	p.do(chromedp.SendKeys(`input[name=only]`, "4"))
	p.waitFor(`location.search.includes("round=r2") && document.querySelector('.log-tabs a[aria-current="page"]')?.textContent.includes("Duo")`)
	p.waitFor(`document.querySelector(".log-detail h3")?.textContent.includes("Team 4")`)
	p.waitFor(`document.activeElement.name === "only" && document.activeElement.value === "4"`)
}

func TestCorrectingAnUnflaggedFinishFromTheLogReordersTheRanking(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(45 * time.Minute), Judge: "j1"},
	)
	f2 := eventIndex(t, deps, func(p contest.Payload) bool { r, ok := p.(contest.FinishRecorded); return ok && r.FinishID == "f2" })
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 900)

	p.do(chromedp.Navigate(base+"/log?round=r1&event="+strconv.Itoa(f2)), chromedp.WaitVisible(".log-detail .log-fold summary"))
	p.click(".log-detail .log-fold summary")
	timeField := `form[data-fix] input[name=time]`
	p.typeInto(timeField, "09:30:00")
	p.do(chromedp.SendKeys(timeField, kb.Enter))
	p.waitFor(`document.querySelector(".log-detail .fix-state")?.textContent.includes("finished at 09:30:00") && location.search.includes("event=` + strconv.Itoa(f2) + `")`)

	corrected, ok := lastEvent(deps).Payload.(contest.FinishTimeCorrected)
	if !ok || corrected.FinishID != "f2" || !corrected.Time.Equal(start.Add(30*time.Minute)) {
		t.Fatalf("logged %#v", lastEvent(deps).Payload)
	}
	if first := contest.Ranking(deps.Contests.Current().State(), "r1")[0]; first.Number != 2 {
		t.Errorf("team %d ranks first, want 2 after its time was corrected", first.Number)
	}
	if !eval[bool](p, `document.querySelector(".log-detail .history-table").textContent.includes("09:30:00")`) {
		t.Error("the report's history does not show the correction")
	}

	p.click(".log-detail .log-fold summary")
	numberField := `form[data-fix] input[name=number]`
	p.typeInto(numberField, "3")
	p.do(chromedp.SendKeys(numberField, kb.Enter))
	p.waitFor(`document.querySelector(".log-detail .fix-state")?.textContent.includes("Counts as number 3")`)
	if renumbered, ok := lastEvent(deps).Payload.(contest.FinishNumberCorrected); !ok || renumbered.Number != 3 {
		t.Errorf("Enter in the number field logged %#v, want the number corrected", lastEvent(deps).Payload)
	}
}

func TestAFinishIsAddedForATeamReachedByTypingItsNumberInTheLog(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 3, "r1", "Zoé")
	now := time.Now()
	record(t, deps, contest.RoundStarted{RoundID: "r1"}, contest.RoundStartCorrected{RoundID: "r1", StartedAt: now.Add(-30 * time.Minute)})
	started := eventIndex(t, deps, func(p contest.Payload) bool { _, ok := p.(contest.RoundStarted); return ok })
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	p := openPage(t, 1280, 900)

	p.do(chromedp.Navigate(base+"/log?round=r1&event="+strconv.Itoa(started)), chromedp.WaitVisible(".log-table"))
	p.click(`input[name=only]`)
	p.do(chromedp.SendKeys(`input[name=only]`, "3"))
	p.waitFor(`location.search.includes("only=3") && !location.search.includes("event=") && document.querySelector(".log-detail h3")?.textContent.includes("Team 3")`)

	add := `form[action="/add/finish"]`
	p.click(`.log-detail .log-fold summary`)
	p.waitFor(`/^\d\d:\d\d:\d\d$/.test(document.querySelector('` + add + ` input[name=time]').value)`)
	at := now.Add(-5 * time.Minute).Format(time.TimeOnly)
	p.typeInto(add+` input[name=time]`, at)
	p.click(add + ` button[type=submit]`)
	p.waitFor(`location.search.includes("only=3") && !document.querySelector('` + add + `') && !!document.querySelector(".log-table .log-pick")`)

	added, ok := lastEvent(deps).Payload.(contest.FinishAdded)
	if !ok || added.Number != 3 || added.Time.Format(time.TimeOnly) != at {
		t.Fatalf("logged %#v", lastEvent(deps).Payload)
	}
	for _, team := range contest.Ranking(deps.Contests.Current().State(), "r1") {
		if team.Number == 3 && !team.Finished {
			t.Error("team 3 has no finish in the ranking")
		}
	}
}

func TestTheLogsRowsSayWhatHappenedUncutAtTheSmallestScreenInFrench(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	at := func(minutes int) time.Time { return start.Add(time.Duration(minutes) * time.Minute) }
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Jade", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: at(40), AdjustedTime: at(39), Judge: "j1"},
		contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "f1", Time: at(41)},
		contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "t1", Number: 2},
		contest.FinishDiscarded{FinishID: "f1"},
		contest.FinishRestored{FinishID: "f1"},
		contest.FinishAdded{FinishID: "f2", Number: 1, Time: at(95)},
		contest.ReportAccepted{ReportID: "f2", Version: "f2"},
		contest.ReportAcceptanceWithdrawn{ReportID: "f2", Version: "f2"},
		contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: at(50), Judge: "j1"},
		contest.FinishCancelled{ID: "x3", FinishID: "f3", Judge: "j1"},
		contest.CountRecorded{ID: "c1", Number: 3, Pieces: 312, Mode: contest.CountRemaining, Judge: "j1", CountedAt: at(80)},
		contest.ReportAccepted{ReportID: "c1", Version: "c1"},
		contest.CountDiscarded{CountID: "c1"},
		contest.CountRestored{CountID: "c1"},
		contest.CountAdded{ID: "c2", Number: 3, Pieces: 1000, Mode: contest.CountPlaced},
	)
	l := openLaptop(t, deps, "/log?lang=fr&round=r1", ".log-table")

	rows := eval[[]string](l.browserPage, `[...document.querySelectorAll(".log-table tbody tr")].reverse().map((row) => {
		const [, , kind, number, detail] = row.cells;
		return [kind, number, detail].map((cell) => cell.textContent).join(" | ");
	})`)
	want := []string{
		"Manche démarrée |  | Solo",
		"Départ corrigé |  | 09:00:00",
		"Arrivée | 2 | 09:39:00",
		"Heure corrigée | 2 | 09:39:00 → 09:41:00",
		"Numéro corrigé | 2 | numéro 1 → 2",
		"Arrivée écartée | 2 | écarté",
		"Arrivée rétablie | 2 | rétabli",
		"Arrivée ajoutée | 1 | 10:35:00",
		"Arrivée acceptée | 1 | accepté",
		"Acceptation retirée | 1 | acceptation retirée",
		"Arrivée | 3 | 09:50:00",
		"Arrivée annulée | 3 | annulée",
		"Comptage | 3 | 312 pièces restantes",
		"Comptage accepté | 3 | accepté",
		"Comptage écarté | 3 | écarté",
		"Comptage rétabli | 3 | rétabli",
		"Comptage ajouté | 3 | 1000 pièces posées",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("rows, oldest first:\n%s\nwant:\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
	cut := eval[[]string](l.browserPage, `[...document.querySelectorAll(".log-table td")].filter((cell) => cell.scrollWidth > cell.clientWidth).map((cell) => cell.textContent + " " + cell.scrollWidth + "/" + cell.clientWidth)`)
	if len(cut) > 0 {
		t.Errorf("cut texts: %q", cut)
	}
	if title := eval[string](l.browserPage, `document.querySelector(".log-table tr:nth-last-child(3) td:last-child").title`); title != "numéro 1, heure 09:39:00" {
		t.Errorf("the finish's full text is %q", title)
	}
}
