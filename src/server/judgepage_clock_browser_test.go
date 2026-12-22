package server_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// clockPhone is a phone whose clock can be off by an offset kept in the page's own storage, so that a reload keeps it.
// Its calls to the laptop go through window.reshape, which a test replaces to delay or lose a reply.
type clockPhone struct{ phone }

const offClock = `{
	const now = Date.now, fetchNow = window.fetch;
	Date.now = () => now() + Number(localStorage.getItem("clockAhead") ?? 0);
	window.reshape = (path, reply) => reply;
	window.fetch = async (path, options) => window.reshape(path, await fetchNow(path, options), options);
}`

func newClockPhone(t *testing.T, base string) clockPhone {
	t.Helper()
	p := clockPhone{newPhoneAt(t, base)}
	p.do(chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: offClock})
		return err
	}))
	p.open("")
	return p
}

func (p clockPhone) setClockAhead(ahead time.Duration) {
	p.t.Helper()
	p.run(fmt.Sprintf(`localStorage.setItem("clockAhead", "%d")`, ahead.Milliseconds()))
}

// tapFinish taps TERMINÉ and gives the laptop's times just before and after.
func (p clockPhone) tapFinish() (before, after time.Time) {
	p.t.Helper()
	p.tab("finish")
	before = time.Now()
	p.click(`[data-act=tap]`)
	return before, time.Now()
}

func (p clockPhone) giveNumber(number string) {
	p.t.Helper()
	p.click(`.row.waiting button[data-act=open]`)
	p.keys(number)
	p.click(`[data-act=confirm_finish]`)
}

func loggedFinish(t *testing.T, deps server.Deps, number int) contest.FinishRecorded {
	t.Helper()
	for _, message := range deps.Contests.Current().State().Messages {
		if f, ok := message.(contest.FinishRecorded); ok && f.Number == number {
			return f
		}
	}
	t.Fatalf("no finish of %d logged", number)
	return contest.FinishRecorded{}
}

// assertBetween allows what the measure of the clock gap may be wrong by.
func assertBetween(t *testing.T, what string, got, before, after time.Time, f contest.FinishRecorded) {
	t.Helper()
	slack := time.Duration(f.ClockGapErrorMS+1) * time.Millisecond
	if f.ClockGapErrorMS <= 0 || slack > time.Second {
		t.Errorf("%s: a clock gap wrong by %d ms at most", what, f.ClockGapErrorMS)
	}
	if got.Before(before.Add(-slack)) || got.After(after.Add(slack)) {
		t.Errorf("%s: %s, want between %s and %s", what, got, before, after)
	}
}

func TestAPhoneWithAnotherTimeGivesTheLaptopsTime(t *testing.T) {
	for _, ahead := range []time.Duration{0, -3 * time.Second, 3 * time.Second, -20 * time.Minute, 20 * time.Minute} {
		t.Run(ahead.String(), func(t *testing.T) {
			deps := newDeps(t)
			judgePageContest(t, deps)
			record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: time.Now().Add(-30 * time.Minute)})
			p := newClockPhone(t, apptest.Serve(t, server.NewLocalNetworkRouter(deps), deps))
			p.setClockAhead(ahead)
			p.signIn("Léa")
			p.run(`window.prompt = (question, shown) => shown`)

			before, after := p.tapFinish()
			shown, err := time.Parse(time.TimeOnly, p.text(".top .clock"))
			if laptop := time.Now().UTC(); err != nil || shown.Sub(time.Date(0, 1, 1, laptop.Hour(), laptop.Minute(), laptop.Second(), 0, time.UTC)).Abs() > 2*time.Second {
				t.Errorf("the page shows %s at %s (%v)", p.text(".top .clock"), laptop, err)
			}
			p.click(`.row.waiting button[data-act=open]`)
			p.click(`[data-act=adjust][data-delta="-5000"]`)
			p.keys("1")
			p.click(`[data-act=confirm_finish]`)
			p.waitFor(allSent)
			adjusted := loggedFinish(t, deps, 1)
			assertBetween(t, "tap", adjusted.TapTime, before, after, adjusted)
			if got := adjusted.PhoneTapTime.Sub(adjusted.TapTime); (got - ahead).Abs() > time.Second/2 {
				t.Errorf("the phone's own time is %s from the laptop's, want %s", got, ahead)
			}
			if !adjusted.AdjustedTime.Equal(adjusted.TapTime.Add(-5 * time.Second)) {
				t.Errorf("adjusted %s from the tap %s, want 5 s before", adjusted.AdjustedTime, adjusted.TapTime)
			}

			p.tapFinish()
			p.click(`.row.waiting button[data-act=open]`)
			p.click(`[data-act=set_time]`)
			p.keys("2")
			p.click(`[data-act=confirm_finish]`)
			p.waitFor(allSent)
			typed := loggedFinish(t, deps, 2)
			if !typed.AdjustedTime.Equal(typed.TapTime.Truncate(time.Second)) {
				t.Errorf("typed the time shown: %s, tapped at %s", typed.AdjustedTime, typed.TapTime)
			}

			p.tab("count")
			p.keys("3")
			p.click(`[data-act=count_next]`)
			p.keys("250")
			before = time.Now()
			p.click(`[data-act=confirm_count]`)
			after = time.Now()
			p.waitFor(allSent)
			for _, c := range contest.LiveCounts(deps.Contests.Current().State()) {
				assertBetween(t, "count", c.Time, before, after, typed)
			}
			for id, code := range openFlags(deps) {
				if code != contest.FlagEarly {
					t.Errorf("%s flagged %s", id, code)
				}
			}
			if issues := p.text(".issues"); issues != "" {
				t.Errorf("the page warns: %q", issues)
			}
		})
	}
}

func TestAFinishTappedOfflineIsCorrectedWithTheLastGap(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	laptop := apptest.StartServer(t, router, deps.Log)
	p := newClockPhone(t, laptop.URL)
	p.setClockAhead(-3 * time.Second)
	p.signIn("Léa")
	p.waitFor(allSent)

	laptop.Stop()
	before, after := p.tapFinish()
	p.giveNumber("1")
	p.waitFor(unreachableLine)
	laptop.Start(router, deps.Log)
	p.waitFor(allSent)
	finish := loggedFinish(t, deps, 1)
	assertBetween(t, "tap", finish.TapTime, before, after, finish)
	if flags := openFlags(deps); len(flags) != 0 {
		t.Errorf("flags %v", flags)
	}
}

func TestAClockChangedOfflineMakesTheFinishUncertainAndTheNextOnesRight(t *testing.T) {
	for _, reloaded := range []bool{false, true} {
		t.Run(fmt.Sprintf("page closed and opened again: %v", reloaded), func(t *testing.T) {
			deps := newFastDeps(t)
			judgePageContest(t, deps)
			router := server.NewLocalhostRouter(deps)
			laptop := apptest.StartServer(t, router, deps.Log)
			p := newClockPhone(t, laptop.URL)
			p.setClockAhead(-3 * time.Second)
			p.signIn("Léa")
			p.waitOfflineReady()

			laptop.Stop()
			// Set back by more than the outage lasts: the measure then comes before the tap by the phone's own clock.
			p.setClockAhead(10 * time.Minute)
			if reloaded {
				p.do(chromedp.Navigate("about:blank"))
				p.open("")
			}
			before, _ := p.tapFinish()
			p.giveNumber("1")
			p.waitFor(notSent(1))
			p.setClockAhead(6 * time.Second)
			laptop.Start(router, deps.Log)
			p.waitWithin(10*time.Second, allSent)
			finish := loggedFinish(t, deps, 1)
			if off := finish.TapTime.Sub(before); off < 9*time.Minute || off > 11*time.Minute {
				t.Errorf("stamped %s after the tap: the time given at the tap was moved", off)
			}
			if gap := finish.NextClockGap.MS; gap < 5500 || gap > 6500 {
				t.Errorf("gap measured next %d ms, want about 6000", gap)
			}
			if code := openFlags(deps)[finish.FinishID]; code != contest.FlagUncertain {
				t.Errorf("flagged %q", code)
			}
			p.waitItem("1 ·", "L'horloge du téléphone a changé\u00a0: l'organisateur vérifie l'heure, vous n'avez rien à faire.")
			if row := p.itemText("1 ·"); strings.Contains(row, "signalé") || strings.Contains(row, "⚑") {
				t.Errorf("the judge's row reads as a mistake: %q", row)
			}
			p.fitsPhone("finish screen with an uncertain time")

			before, after := p.tapFinish()
			p.giveNumber("2")
			p.waitFor(allSent)
			next := loggedFinish(t, deps, 2)
			assertBetween(t, "next tap", next.TapTime, before, after, next)
			if flags := openFlags(deps); len(flags) != 1 {
				t.Errorf("flags %v, want the first finish's only", flags)
			}
		})
	}
}

func TestASlowReplyNeitherMovesTheTimeNorRaisesTheFlag(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	p := newClockPhone(t, apptest.Serve(t, server.NewLocalNetworkRouter(deps), deps))
	p.setClockAhead(-3 * time.Second)
	p.signIn("Léa")
	p.waitFor(allSent)

	// All the delay is on the way back: the measure is off by about half of it.
	p.run(`window.reshape = async (path, reply) => { await new Promise(done => setTimeout(done, 3000)); return reply; }`)
	p.tapFinish()
	p.giveNumber("1")
	p.waitWithin(12*time.Second, allSent)
	slow := loggedFinish(t, deps, 1)
	if slow.NextClockGap.ErrorMS < 1500 || slow.NextClockGap.MS < -2000 {
		t.Fatalf("the reply was not slow: %+v", slow)
	}
	before, after := p.tapFinish()
	p.giveNumber("2")
	p.waitWithin(12*time.Second, allSent)
	next := loggedFinish(t, deps, 2)
	assertBetween(t, "tap after the slow replies", next.TapTime, before, after, next)
	if flags := openFlags(deps); len(flags) != 0 {
		t.Errorf("flags %v", flags)
	}
}

func TestAFinishResentAfterALostReplySaysTheSameThoughTheClockChanged(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newClockPhone(t, apptest.Serve(t, server.NewLocalNetworkRouter(deps), deps))
	p.signIn("Léa")
	p.waitFor(allSent)
	p.run(`window.lost = 0; window.reshape = (path, reply, options) => {
		if (!options.body?.includes("finish") || window.lost > 0) return reply;
		window.lost++;
		localStorage.setItem("clockAhead", "60000");
		throw new TypeError("reply lost");
	}`)
	p.tapFinish()
	p.giveNumber("1")
	p.waitFor(`window.lost === 1`)
	p.waitFor(notSent(1))
	// The page opened again measures the clock before it sends.
	p.open("")
	p.waitFor(allSent)
	p.tab("list")
	p.waitItem("1 ·", "envoyé")
	assertEachLoggedOnce(t, deps, 1)
	if finish := loggedFinish(t, deps, 1); finish.NextClockGap.MS > 1000 {
		t.Errorf("logged %+v, want the gap measured before the first send", finish)
	}
}

func TestWhatAnEarlierVersionLeftOnThePhoneIsSentAsItWas(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newClockPhone(t, apptest.Serve(t, server.NewLocalNetworkRouter(deps), deps))
	p.setClockAhead(-3 * time.Second)
	p.signIn("Léa")
	p.waitFor(allSent)
	tapped := time.Now().Add(-time.Minute).UTC().Truncate(time.Millisecond)
	eval[bool](p.browserPage, fmt.Sprintf(`new Promise((resolve, reject) => {
		const open = indexedDB.open("puzzle-judge");
		open.onsuccess = () => {
			const tx = open.result.transaction("kv", "readwrite");
			const kv = tx.objectStore("kv");
			const saved = kv.get("judge");
			saved.onsuccess = () => kv.put({
				contestId: saved.result.contestId, clockGap: -3000,
				waiting: [{id: "old-tap", tapTime: %[1]d, adjustedTime: null}],
				outbox: [{id: "old-finish", kind: "finish", number: 1, tapTime: %[1]d, adjustedTime: null, clockGap: -3000,
					madeAt: %[1]d, status: "not_sent", flag: null}],
			}, "judge");
			tx.oncomplete = () => resolve(true);
			tx.onabort = () => reject(tx.error);
		};
	})`, tapped.UnixMilli()))
	p.open("")
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 1`)
	p.waitFor(allSent)
	p.giveNumber("2")
	p.waitFor(allSent)
	for number := 1; number <= 2; number++ {
		if f := loggedFinish(t, deps, number); f.ClockCorrected() || !f.TapTime.Equal(tapped) {
			t.Errorf("%d logged as %+v, want the time %s, not corrected", number, f, tapped)
		}
	}
	if flags := openFlags(deps); strings.Contains(fmt.Sprint(flags), contest.FlagUncertain) {
		t.Errorf("flags %v", flags)
	}
}
