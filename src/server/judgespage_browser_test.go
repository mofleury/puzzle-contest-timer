package server_test

import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func openJudgesView(t *testing.T, deps server.Deps, path string) laptop {
	t.Helper()
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	l := laptop{t: t, ctx: apptest.Browser(t, 40*time.Second)}
	l.do(chromedp.EmulateViewport(1024, 768), chromedp.Navigate(base+path), chromedp.WaitReady(chromedp.CSS("#judges-tiles")))
	return l
}

// shownCodes lists the routes of the codes visible in a dialog.
const shownCodes = `(id) => [...document.querySelectorAll("#" + id + " figure[data-route]")].filter((f) => f.checkVisibility()).map((f) => f.dataset.route).join(",")`

func TestJudgesDisplayFillsTheWindowWithOneCodeAndSwitchesRoute(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	deps.Tunnel.Runner.Start(newFake(t, tunnel.State{Status: tunnel.Up}))
	record(t, deps, contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "h1"})
	l := openJudgesView(t, deps, "/judges?lang=fr")

	l.click(`#judges button[data-open-dialog="judges-display"]`)
	l.waitFor(`document.getElementById("judges-display").open`)
	if !l.is(`(() => { const r = document.getElementById("judges-display").getBoundingClientRect(); return r.width >= innerWidth - 1 && r.height >= innerHeight - 1; })()`) {
		t.Error("the display does not fill the window")
	}
	if got := l.text(`(` + shownCodes + `)("judges-display")`); got != "internet" {
		t.Fatalf("codes shown %q, want only internet's", got)
	}
	if got := l.text(`document.getElementById("judges-joined").textContent.trim()`); got != "1 juge connecté : Léa" {
		t.Errorf("joined %q", got)
	}
	if l.count(`document.querySelectorAll("#judges-display button[data-route]").length`) < 2 {
		t.Skip("this test needs the machine on a local network")
	}
	l.click(`#judges-display button[data-route="local-0"]`)
	if got := l.text(`(` + shownCodes + `)("judges-display")`); got != "local-0" {
		t.Errorf("after the switch, codes shown %q, want only local-0", got)
	}
	if got := l.text(`document.querySelector('#judges-display button[aria-pressed="true"]').dataset.route`); got != "local-0" {
		t.Errorf("pressed route %q", got)
	}
	if got := l.text(`getComputedStyle(document.querySelector('#judges-display figure[data-route="local-0"] path')).fill`); got != "rgb(20, 83, 45)" {
		t.Errorf("local code ink %q, want dark green", got)
	}
	l.click(`#judges-display .display-close button`)
	l.waitFor(`!document.getElementById("judges-display").open`)
}

func TestSigningOutAJudgeNeedsItsConfirmation(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	record(t, deps, contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "h1"})
	l := openJudgesView(t, deps, "/judges")

	l.click(`#judge-j1 button[data-open-dialog]`)
	l.waitFor(`document.getElementById("sign-out-j1").open`)
	l.click(`#sign-out-j1 form[method="dialog"] button`)
	l.waitFor(`!document.getElementById("sign-out-j1").open`)
	if deps.Store.State().Judges["j1"].SignedOut {
		t.Fatal("Keep signed in signed the judge out")
	}

	l.click(`#judge-j1 button[data-open-dialog]`)
	l.waitFor(`document.getElementById("sign-out-j1").open`)
	l.click(`#sign-out-j1 button.danger`)
	l.waitFor(`location.pathname === "/judges" && document.readyState === "complete" && !document.getElementById("judge-j1")`)
	if !deps.Store.State().Judges["j1"].SignedOut {
		t.Error("the confirmed sign-out did not sign the judge out")
	}
}

func TestJudgesViewFitsAt1024InFrenchAndOpensTheTunnelDialogFromItsTile(t *testing.T) {
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	record(t, deps, contest.JudgeSignedIn{JudgeID: "j1", Name: "Anne-Laure Baechler-Schwarzenbach de Montmollin", TokenHash: "h1"})
	l := openJudgesView(t, deps, "/judges?lang=fr")
	if l.is(`document.documentElement.scrollWidth > innerWidth`) {
		t.Error("the page scrolls sideways at 1024 px")
	}
	if !l.is(`(() => { const t = [...document.querySelectorAll(".tile")].map((e) => e.getBoundingClientRect().top); return t.length === 3 && t.every((v) => v === t[0]); })()`) {
		t.Error("the three tiles are not on one row")
	}
	l.click(`#tunnel button[data-open-dialog="tunnel-dialog"]`)
	l.waitFor(`document.getElementById("tunnel-dialog").open`)
	if !l.is(`(() => { const i = document.querySelector('#tunnel-dialog input[name="address"]'); return i.scrollWidth <= i.clientWidth && i.getBoundingClientRect().width > 300; })()`) {
		t.Error("the address field is too narrow for its placeholder (L15)")
	}
}
