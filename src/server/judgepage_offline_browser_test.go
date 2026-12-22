package server_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const (
	allSent           = `document.querySelector(".top .pill.ok") !== null`
	unreachableLine   = `document.querySelector(".issues")?.innerText.includes("Ordinateur injoignable : tout est gardé ici") === true`
	noUnreachableLine = `!(document.querySelector(".issues")?.innerText.includes("Ordinateur injoignable") ?? false)`
)

func notSent(n int) string {
	label := fmt.Sprintf("%d non envoyé · Envoyer", n)
	if n > 1 {
		label = fmt.Sprintf("%d non envoyés · Envoyer", n)
	}
	return fmt.Sprintf(`document.querySelector(".top .pill.warn")?.innerText === %q`, label)
}

// setOffline cuts or restores the phone's network. Chrome applies a page's emulation to the page's own requests only,
// so each service worker gets it too, through its own session.
func (p phone) setOffline(offline bool) {
	p.t.Helper()
	conditions := []*network.Conditions{}
	if offline {
		conditions = append(conditions, &network.Conditions{Offline: true})
	}
	targets, err := chromedp.Targets(p.ctx)
	if err != nil {
		p.t.Fatal(err)
	}
	own := chromedp.FromContext(p.ctx).BrowserContextID
	for _, info := range targets {
		if info.Type != "service_worker" || info.BrowserContextID != own {
			continue
		}
		worker, attached := p.workers[info.TargetID]
		if !attached {
			var cancel context.CancelFunc
			worker, cancel = chromedp.NewContext(p.ctx, chromedp.WithTargetID(info.TargetID))
			p.t.Cleanup(cancel)
			p.workers[info.TargetID] = worker
		}
		if _, err := chromedp.Call(worker, network.EmulateNetworkConditionsByRule, network.EmulateNetworkConditionsByRuleParams{MatchedNetworkConditions: conditions}); err != nil {
			p.t.Fatal(err)
		}
	}
	if offline && len(p.workers) == 0 {
		p.t.Fatal("no service worker to set offline")
	}
	if _, err := chromedp.Call(p.ctx, network.EmulateNetworkConditionsByRule, network.EmulateNetworkConditionsByRuleParams{MatchedNetworkConditions: conditions}); err != nil {
		p.t.Fatal(err)
	}
	if _, err := chromedp.Call(p.ctx, network.OverrideNetworkState, network.OverrideNetworkStateParams{Offline: offline, DownloadThroughput: -1, UploadThroughput: -1}); err != nil {
		p.t.Fatal(err)
	}
}

// waitOfflineReady waits until the service worker controls the page and has kept every file of the page.
func (p phone) waitOfflineReady() {
	p.t.Helper()
	p.waitFor(`navigator.serviceWorker.controller !== null`)
	p.waitFor(`caches.open("judge-v1").then(cache => cache.keys()).then(keys => keys.length === 9)`)
}

// assertCacheHoldsOnlyTheApp fails when the service worker kept a response that did not come from the app.
func (p phone) assertCacheHoldsOnlyTheApp() {
	p.t.Helper()
	notFromApp := eval[[]string](p.browserPage, `(async () => {
		const cache = await caches.open("judge-v1");
		const bad = [];
		for (const request of await cache.keys()) {
			const res = await cache.match(request);
			if (res.headers.get("X-Puzzle-Timer") !== "1" || res.headers.has("ngrok-error-code") || res.status !== 200) {
				bad.push(request.url + " " + res.status);
			}
		}
		const names = await caches.keys();
		if (names.join() !== "judge-v1") bad.push("caches: " + names.join());
		return bad;
	})()`)
	if len(notFromApp) > 0 {
		p.t.Errorf("the service worker kept responses that are not the app's: %v", notFromApp)
	}
}

// judgeMessagesLogged counts the judges' finishes, cancels and counts in the log by their ID.
func judgeMessagesLogged(deps server.Deps) map[string]int {
	logged := map[string]int{}
	for _, event := range deps.Contests.Current().Events() {
		switch m := event.Payload.(type) {
		case contest.FinishRecorded:
			logged[m.FinishID]++
		case contest.FinishCancelled:
			logged[m.ID]++
		case contest.CountRecorded:
			logged[m.ID]++
		}
	}
	return logged
}

func assertEachLoggedOnce(t *testing.T, deps server.Deps, want int) {
	t.Helper()
	logged := judgeMessagesLogged(deps)
	if len(logged) != want {
		t.Errorf("%d judge messages logged, want %d: %v", len(logged), want, logged)
	}
	for id, n := range logged {
		if n != 1 {
			t.Errorf("message %s logged %d times", id, n)
		}
	}
}

// Chrome's offline emulation still lets a page's request through on a connection already open now and then, so the
// laptop is stopped too while the phone is offline: nothing can reach it, and a page shown comes from the cache.
func TestJudgePageWorksOfflineAndReloadsFromTheServiceWorker(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	laptop := apptest.StartServer(t, router, deps.Log)
	p := newPhoneAt(t, laptop.URL)
	p.signIn("Léa")
	p.waitOfflineReady()

	p.setOffline(true)
	laptop.Stop()
	p.recordFinish("2")
	p.waitFor(notSent(1))
	p.waitFor(unreachableLine)
	p.fitsPhone("finish screen with the unreachable line")

	p.open("")
	p.waitFor(`document.querySelector(".tabs") !== null`)
	if name := p.text(".top .name"); name != "Juge\u00a0: Léa" {
		t.Errorf("after the offline reload the header shows %q, want still signed in", name)
	}
	p.waitFor(notSent(1))
	p.tab("list")
	p.waitItem("2 ·", "non envoyé")

	laptop.Start(router, deps.Log)
	p.setOffline(false)
	p.waitWithin(3*time.Second, allSent)
	p.waitItem("2 ·", "envoyé")
	p.waitFor(noUnreachableLine)
	finishes := judgeFinishes(deps)
	if len(finishes) != 1 || finishes[0].Number != 2 {
		t.Fatalf("logged finishes %+v, want one for 2", finishes)
	}
	assertEachLoggedOnce(t, deps, 1)
}

func TestQueuedItemsAreSentOnceAfterALaptopRestart(t *testing.T) {
	dataDir := t.TempDir()
	deps := apptest.NewDepsIn(t, dataDir)
	judgePageContest(t, deps)
	laptop := apptest.StartServer(t, server.NewLocalNetworkRouter(deps), deps.Log)
	p := newPhoneAt(t, laptop.URL)
	p.signIn("Léa")
	p.recordFinish("1")
	p.waitFor(allSent)

	laptop.Stop()
	p.recordFinish("2")
	p.tab("count")
	p.keys("3")
	p.click(`[data-act=count_next]`)
	p.keys("250")
	p.click(`[data-act=confirm_count]`)
	p.waitFor(notSent(2))
	p.waitFor(unreachableLine)

	restarted := apptest.NewDepsIn(t, dataDir)
	laptop.Start(server.NewLocalNetworkRouter(restarted), restarted.Log)
	p.waitWithin(12*time.Second, allSent)
	p.waitFor(noUnreachableLine)
	assertEachLoggedOnce(t, restarted, 3)

	p.open("")
	p.waitFor(allSent)
	assertEachLoggedOnce(t, restarted, 3)
}

func TestRevokedJudgeKeepsItemsQueuedUntilSigningInAgain(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")
	first := contest.SignedInJudges(deps.Contests.Current().State())[0]
	record(t, deps, contest.JudgeSignedOut{JudgeID: first.ID})

	p.recordFinish("2")
	p.waitFor(`document.querySelector(".issues")?.innerText.includes("Déconnecté : tout est gardé ici") === true`)
	p.waitFor(notSent(1))
	if n := len(judgeFinishes(deps)); n != 0 {
		t.Fatalf("%d finishes logged from a signed-out judge", n)
	}

	p.click(`.issue [data-act=signin_again]`)
	p.waitFor(`document.querySelector("#signin-pin") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-pin"), judgePin))
	p.click(`.signin button[type=submit]`)
	p.waitFor(allSent)
	finishes := judgeFinishes(deps)
	if len(finishes) != 1 || finishes[0].Number != 2 {
		t.Fatalf("logged finishes %+v, want one for 2", finishes)
	}
	if finishes[0].Judge == first.ID {
		t.Errorf("the finish was logged under the revoked sign-in %s, want the new one", first.ID)
	}
	assertEachLoggedOnce(t, deps, 1)
}

func TestJudgePageThroughAFakeNgrokNeverCachesItsPages(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	edge := apptest.NewFakeNgrok(t, apptest.Serve(t, server.NewTunnelRouter(deps), deps))
	p := newPhoneAt(t, edge.URL)

	p.do(chromedp.Navigate(edge.URL + "/judge/#pin=" + judgePin))
	p.waitFor(`document.querySelector("#ngrok-visit") !== null`)
	p.click("#ngrok-visit")
	p.waitFor(`document.querySelector("#signin-name") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)
	p.waitOfflineReady()
	p.assertCacheHoldsOnlyTheApp()

	edge.SetAppStopped(true)
	p.open("")
	if name := p.text(".top .name"); name != "Juge : Léa" {
		t.Errorf("with the app stopped the reload shows %q, want the cached page, signed in", name)
	}
	p.recordFinish("1")
	p.waitFor(notSent(1))
	p.waitFor(unreachableLine)
	p.open("")
	p.waitFor(notSent(1))
	p.assertCacheHoldsOnlyTheApp()

	// A browser that never clicked through: only the service worker's skip header keeps the warning page out.
	p.run(`document.cookie = "` + apptest.NgrokWarningCookie + `=; max-age=0; path=/"`)
	edge.SetAppStopped(false)
	pageGets := edge.Requests("/judge/")
	p.open("")
	if edge.Requests("/judge/") == pageGets {
		t.Error("the reload did not get the page from the app, only from the cache")
	}
	p.waitFor(allSent)
	p.waitFor(noUnreachableLine)
	p.assertCacheHoldsOnlyTheApp()
	assertEachLoggedOnce(t, deps, 1)
}

func TestNothingIsSentWhileTheOutboxIsEmpty(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	edge := apptest.NewFakeNgrok(t, apptest.Serve(t, server.NewTunnelRouter(deps), deps))
	p := newPhoneAt(t, edge.URL)
	p.do(chromedp.Navigate(edge.URL + "/judge/#pin=" + judgePin))
	p.click("#ngrok-visit")
	p.waitFor(`document.querySelector("#signin-name") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(allSent)
	contestGets := edge.Requests("/api/judge/contest")
	p.open("")
	for deadline := time.Now().Add(5 * time.Second); edge.Requests("/api/judge/contest") == contestGets; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the page load did not get the contest data")
		}
	}

	contestGets = edge.Requests("/api/judge/contest")
	p.run(`dispatchEvent(new Event("online")); document.dispatchEvent(new Event("visibilitychange"))`)
	p.do(chromedp.Sleep(3 * deps.Timings.JudgeRetry))
	if n := edge.Requests("/api/judge/batch"); n != 0 {
		t.Errorf("%d batches sent with nothing to send", n)
	}
	if n := edge.Requests("/api/judge/contest") - contestGets; n != 0 {
		t.Errorf("%d more contest data requests while idle, want none", n)
	}
}

func TestQueuedItemsResendOnEachTrigger(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	edge := apptest.NewFakeNgrok(t, apptest.Serve(t, server.NewTunnelRouter(deps), deps))
	p := newPhoneAt(t, edge.URL)
	p.do(chromedp.Navigate(edge.URL + "/judge/#pin=" + judgePin))
	p.click("#ngrok-visit")
	p.waitFor(`document.querySelector("#signin-name") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)

	// Each trigger runs right after a failed send, well before the page's own retry.
	for i, trigger := range []func(){
		func() { p.run(`document.dispatchEvent(new Event("visibilitychange"))`) },
		func() { p.run(`dispatchEvent(new Event("online"))`) },
		func() { p.click(`.top .pill.warn[data-act=send]`) },
	} {
		edge.SetAppStopped(true)
		p.recordFinish("1")
		p.waitFor(unreachableLine)
		edge.SetAppStopped(false)
		trigger()
		p.waitWithin(3*time.Second, allSent)
		p.waitFor(noUnreachableLine)
		assertEachLoggedOnce(t, deps, i+1)
	}
}

func TestQueuedItemsResendOnTheirOwn(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	edge := apptest.NewFakeNgrok(t, apptest.Serve(t, server.NewTunnelRouter(deps), deps))
	p := newPhoneAt(t, edge.URL)
	p.do(chromedp.Navigate(edge.URL + "/judge/#pin=" + judgePin))
	p.click("#ngrok-visit")
	p.waitFor(`document.querySelector("#signin-name") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)

	edge.SetAppStopped(true)
	p.recordFinish("2")
	p.waitFor(unreachableLine)
	p.waitFor(notSent(1))
	edge.SetAppStopped(false)
	p.waitFor(allSent)
	p.waitFor(noUnreachableLine)
	assertEachLoggedOnce(t, deps, 1)
}

func TestClockGapShowsInTheIssuesFooter(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	edge := apptest.NewFakeNgrok(t, apptest.Serve(t, server.NewTunnelRouter(deps), deps))
	edge.SetLaptopClockAhead(3 * time.Second)
	p := newPhoneAt(t, edge.URL)
	p.do(chromedp.Navigate(edge.URL + "/judge/#pin=" + judgePin))
	p.click("#ngrok-visit")
	p.waitFor(`document.querySelector("#signin-name") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".issues")?.innerText.includes("⚠ Horloge décalée de 3 s : activez l'heure automatique") === true`)

	edge.SetAppStopped(true)
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting") !== null`)
	p.click(`.row.waiting button[data-act=open]`)
	p.keys("2")
	p.click(`[data-act=confirm_finish]`)
	p.waitFor(unreachableLine)
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting") !== null`)
	p.click(`.row.waiting button[data-act=open]`)
	p.fitsPhone("number pad with two issue lines")
	if hidden := eval[bool](p.browserPage, `document.querySelector(".confirm").getBoundingClientRect().bottom >
		document.querySelector(".issues").getBoundingClientRect().top`); hidden {
		t.Error("the confirm key is under the issues footer")
	}
	p.click(`[data-act="nav"][data-screen="back"]`)

	edge.SetAppStopped(false)
	p.click(`.top .pill.warn[data-act=send]`)
	p.waitFor(allSent)
	finishes := judgeFinishes(deps)
	if len(finishes) != 1 {
		t.Fatalf("logged finishes %+v, want one", finishes)
	}
	message := deps.Contests.Current().State().Messages[finishes[0].ID].(contest.FinishRecorded)
	if message.ClockGapMS > -2500 || message.ClockGapMS < -3500 {
		t.Errorf("logged %+v, want a clock gap of about -3000 ms", message)
	}

	edge.SetLaptopClockAhead(0)
	p.open("")
	p.waitFor(`!(document.querySelector(".issues")?.innerText.includes("Horloge") ?? false)`)
}
