package server_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
)

func TestAnUnreadableTypedTimeTellsTheJudgeItIsNotChanged(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Judith")
	p.click(`[data-act=tap]`)
	p.click(`.row.waiting button[data-act=open]`)
	refused := `!document.getElementById("toast").hidden && document.getElementById("toast").innerText === "Heure inchangée : saisissez-la au format HH:MM:SS."`

	p.run(`window.prompt = () => null`)
	p.click(`[data-act=set_time]`)
	if eval[bool](p.browserPage, refused) {
		t.Error("closing the prompt says the time is unreadable")
	}
	for _, typed := range []string{"25:99", "midi"} {
		p.run(fmt.Sprintf(`document.getElementById("toast").hidden = true; window.prompt = () => %q`, typed))
		p.click(`[data-act=set_time]`)
		p.waitFor(refused)
		p.assertFits("#toast")
	}
}

func TestTheJudgesTypedTimeIsOnTheDayClosestToTheTap(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name        string
		tapped      time.Time
		typed       string
		wanted      time.Time
		phoneInZone string
	}{
		{"back over midnight", time.Date(2026, 12, 21, 0, 2, 0, 0, time.UTC), "23:58:00", time.Date(2026, 12, 20, 23, 58, 0, 0, time.UTC), "UTC"},
		{"forward over midnight", time.Date(2026, 12, 20, 23, 58, 0, 0, time.UTC), "0h02", time.Date(2026, 12, 21, 0, 2, 0, 0, time.UTC), "UTC"},
		{"the same day", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), "14:59:30", time.Date(2026, 12, 20, 14, 59, 30, 0, time.UTC), "UTC"},
		{"back over the clocks' change", time.Date(2026, 10, 25, 4, 0, 0, 0, zurich), "23:58:00", time.Date(2026, 10, 24, 23, 58, 0, 0, zurich), "Europe/Zurich"},
		{"an hour and minutes past the last ones, refused", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), "25:99", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), "UTC"},
		{"24:00, refused", time.Date(2026, 12, 20, 23, 58, 0, 0, time.UTC), "24:00", time.Date(2026, 12, 20, 23, 58, 0, 0, time.UTC), "UTC"},
		{"seconds past the last ones, refused", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), "14:58:60", time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC), "UTC"},
	} {
		t.Run(test.name, func(t *testing.T) {
			deps := apptest.NewDepsAt(t, func() time.Time { return test.tapped })
			judgePageContest(t, deps)
			p := newPhone(t, deps)
			p.do(chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
				if _, err := cdp.Call(ctx, target, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: test.phoneInZone}); err != nil {
					return err
				}
				script := fmt.Sprintf(`Date.now = () => %d; performance.now = () => 0; window.prompt = () => %q;`, test.tapped.UnixMilli(), test.typed)
				_, err := cdp.Call(ctx, target, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: script})
				return err
			}))
			p.signIn("Judith")
			p.click(`[data-act=tap]`)
			p.click(`.row.waiting button[data-act=open]`)
			p.click(`[data-act=set_time]`)
			p.keys("1")
			p.click(`[data-act=confirm_finish]`)
			p.waitFor(`document.querySelector(".row.waiting") === null`)
			for deadline := time.Now().Add(waitTimeout); len(judgeFinishes(deps)) == 0 && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}
			finishes := judgeFinishes(deps)
			if len(finishes) != 1 || !finishes[0].Time.Equal(test.wanted) || !finishes[0].TapTime.Equal(test.tapped) {
				t.Errorf("recorded %+v, want the time %s", finishes, test.wanted)
			}
		})
	}
}

// cutOrOverflowing tells whether the element matching a selector has text outside its box, or the page scrolls sideways.
const cutOrOverflowing = `(selector) => {
	const shown = document.querySelector(selector);
	return shown.getClientRects().length === 0 || shown.scrollWidth > shown.clientWidth ||
		shown.getBoundingClientRect().right > innerWidth || document.documentElement.scrollWidth > innerWidth;
}`

func (p browserPage) assertFits(selector string) {
	p.t.Helper()
	if eval[bool](p, fmt.Sprintf(`(%s)(%q)`, cutOrOverflowing, selector)) {
		p.t.Errorf("%s does not fit: %q", selector, p.text(selector))
	}
}

func TestConfirmationsWithTheElapsedTimeFitTheirLineInFrench(t *testing.T) {
	deps := newFastDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "late", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "later", Number: 2, TapTime: start.Add(110 * time.Minute), Judge: "j1"},
	)
	l := openRoundsView(t, deps, "/?lang=fr")
	correct := func(id, typed, want string) {
		t.Helper()
		l.click(`#todo-` + id + ` [data-toggle]`)
		l.typeInto(`#todo-`+id+` input[name=time]`, typed)
		l.click(`#todo-` + id + ` button[formaction$="correct-time"]`)
		done := `#todo-` + id + ` > .todo-done`
		l.waitFor(fmt.Sprintf(`document.querySelector(%q)?.innerText.includes(%q)`, done, want))
		l.assertFits(done)
	}
	correct("late", "10:20:00", "Heure corrigée : 10:20:00 (1:20:00)")
	correct("later", "10:45:00", "Heure corrigée : 10:45:00 (1:45:00)")

	l.click(`#todo-missing-r1 [data-toggle]`)
	l.click(`#todo-team-3 [data-open-form="finish"]`)
	l.typeInto(`#todo-team-3 form[data-form="finish"] input[name=time]`, "10:10:00")
	l.click(`#todo-team-3 form[data-form="finish"] button.primary`)
	l.waitFor(`document.querySelector("#todo-team-3 > .todo-done").innerText.includes("Arrivée ajoutée : 10:10:00 (1:10:00)")`)
	l.assertFits(`#todo-team-3 > .todo-done`)
}

func TestATimeLimitOverADayWarnsBesideItsFieldAndIsSaved(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	p, base := setupBrowser(t, deps)
	const added, listed = `.add-round .long-limit`, `#round-r1-long-limit`
	hidden := func(selector string) bool {
		return eval[bool](p, fmt.Sprintf(`document.querySelector(%q).getClientRects().length === 0`, selector))
	}
	p.do(chromedp.Navigate(base+"/setup?lang=fr"), chromedp.WaitVisible("#round-r1-minutes"))
	if !hidden(added) || !hidden(listed) {
		t.Fatal("a warning shows for no long time limit")
	}
	for _, field := range []struct{ minutes, warning string }{
		{`.add-round input[name=time_limit_minutes]`, added},
		{`#round-r1-minutes`, listed},
	} {
		p.typeInto(field.minutes, "1440")
		if !hidden(field.warning) {
			t.Errorf("%s warns at 24 hours", field.minutes)
		}
		p.typeInto(field.minutes, "1441")
		if hidden(field.warning) {
			t.Fatalf("%s does not warn over 24 hours", field.minutes)
		}
		p.assertFits(field.warning)
		if gap := eval[float64](p, fmt.Sprintf(`document.querySelector(%q).getBoundingClientRect().top - document.querySelector(%q).getBoundingClientRect().bottom`, field.warning, field.minutes)); gap < 0 || gap > 24 {
			t.Errorf("the warning is %.0f px below its field", gap)
		}
	}

	p.do(chromedp.Focus("#contest-name"))
	p.waitFor(`document.getElementById("setup-toast").innerText.includes("Solo")`)
	if got := deps.Contests.Current().Setup().Rounds[0].TimeLimitSeconds; got != 1441*60 {
		t.Errorf("saved a time limit of %d s", got)
	}
	p.do(chromedp.Reload(), chromedp.WaitVisible(listed))
	if !hidden(added) || !hidden(`#round-r2-long-limit`) {
		t.Error("another round's field warns")
	}
}
