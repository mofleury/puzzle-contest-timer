package server_test

import (
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func contestBrowser(t *testing.T, deps server.Deps) (browserPage, string) {
	t.Helper()
	return openPage(t, 1280, 800), apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
}

func openContestMenu(p browserPage, base string) {
	p.t.Helper()
	p.do(chromedp.Navigate(base+"/"), chromedp.WaitVisible(".contest-button"))
	p.click(".contest-button")
	p.waitFor(`document.querySelector(".contest-menu .contest-new-form") !== null`)
}

func namedContest(t *testing.T, deps server.Deps, name string) string {
	t.Helper()
	folder := otherContest(t, deps, name)
	entries, err := deps.Contests.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Folder == folder {
			setName(t, entry.Store, name)
		}
	}
	return folder
}

func TestBrowserCreatesAContestAndLandsOnItsSetup(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	p, base := contestBrowser(t, deps)
	openContestMenu(p, base)

	p.typeInto(".contest-new-form [name=name]", "Practice day")
	p.typeInto(".contest-new-form [name=date]", "28.02.2027")
	p.click(".contest-new-form button[type=submit]")

	p.waitFor(`location.pathname === "/setup" && document.querySelector(".contest-button-name").innerText === "Practice day"`)
	p.waitFor(`document.querySelector(".contest-notice").innerText.includes("Practice day is open")`)
	p.click(".contest-notice-ok")
	p.waitFor(`document.querySelector(".contest-notice").hidden`)
	if got := eval[string](p, `document.getElementById("contest-name").value`); got != "Practice day" {
		t.Errorf("setup name %q", got)
	}
}

func TestBrowserMenuClosesOnSecondClickEscapeAndClickOutside(t *testing.T) {
	deps := newDeps(t)
	p, base := contestBrowser(t, deps)
	openContestMenu(p, base)
	p.click(".contest-button")
	p.waitFor(`document.querySelector(".contest-menu").hidden`)

	p.click(".contest-button")
	p.waitFor(`!document.querySelector(".contest-menu").hidden`)
	p.do(chromedp.KeyEvent("\x1b"))
	p.waitFor(`document.querySelector(".contest-menu").hidden`)

	p.click(".contest-button")
	p.waitFor(`!document.querySelector(".contest-menu").hidden`)
	p.click("main")
	p.waitFor(`document.querySelector(".contest-menu").hidden`)
}

func TestBrowserDeletesAContestOnlyOnceItsNameIsTyped(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	other := namedContest(t, deps, "Old practice")
	p, base := contestBrowser(t, deps)
	openContestMenu(p, base)

	p.click(".contest-delete-ask")
	p.waitFor(`!document.querySelector(".contest-delete-form").hidden && document.querySelector(".contest-delete-go").disabled`)
	p.typeInto(".contest-delete-form [name=name]", "Old pract")
	if !eval[bool](p, `document.querySelector(".contest-delete-go").disabled`) {
		t.Fatal("delete enabled before the name matches")
	}
	p.typeInto(".contest-delete-form [name=name]", "Old practice")
	p.waitFor(`!document.querySelector(".contest-delete-go").disabled`)
	p.run(`window.beforeDelete = true`)
	p.click(".contest-delete-go")

	p.waitFor(`window.beforeDelete === undefined && !location.search.includes("error")`)
	for _, folder := range folders(t, deps) {
		if folder == other {
			t.Errorf("contest %s not deleted", other)
		}
	}
}

func TestBrowserAsksBeforeLeavingAContestWithARunningRound(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	open := deps.Contests.CurrentFolder()
	other := namedContest(t, deps, "Next year")
	p, base := contestBrowser(t, deps)
	openContestMenu(p, base)

	p.click(".contest-open-form button")
	p.waitFor(`document.querySelector("dialog.contest-dialog[open]") !== null`)
	if got := p.text("dialog.contest-dialog h2"); got != "A round is running" {
		t.Errorf("dialog title %q", got)
	}
	if got := p.text(".contest-dialog .contest-dialog-buttons button:first-child"); got != "Stay on Puzzle day" {
		t.Errorf("stay button %q", got)
	}
	p.click(".contest-dialog .contest-dialog-buttons button:first-child")
	p.waitFor(`document.querySelector("dialog.contest-dialog") === null`)
	if deps.Contests.CurrentFolder() != open {
		t.Fatal("the contest changed after Stay")
	}

	p.click(".contest-open-form button")
	p.waitFor(`document.querySelector("dialog.contest-dialog[open]") !== null`)
	if got := p.text(".contest-dialog .contest-dialog-buttons button:last-child"); got != "Open Next year anyway" {
		t.Errorf("go button %q", got)
	}
	p.click(".contest-dialog .contest-dialog-buttons button:last-child")
	p.waitFor(`document.querySelector(".contest-button-name").innerText === "Next year"`)
	if deps.Contests.CurrentFolder() != other {
		t.Errorf("open contest %q, want %q", deps.Contests.CurrentFolder(), other)
	}
}

func TestBrowserOpensWithoutAskingWhenNoRoundRuns(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	namedContest(t, deps, "Next year")
	p, base := contestBrowser(t, deps)
	openContestMenu(p, base)

	p.click(".contest-open-form button")
	p.waitFor(`document.querySelector(".contest-button-name").innerText === "Next year" && document.querySelector(".contest-notice") !== null`)
}

func TestBrowserCoversAStaleTabWhenAnotherContestIsOpened(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	other := namedContest(t, deps, "Next year")
	p, base := contestBrowser(t, deps)
	p.do(chromedp.Navigate(base+"/setup"), chromedp.WaitVisible(".contest-button"))
	if !eval[bool](p, `document.querySelector(".contest-stale").hidden`) {
		t.Fatal("overlay shown before any switch")
	}

	if err := deps.Contests.Switch(other); err != nil {
		t.Fatal(err)
	}

	p.waitFor(`!document.querySelector(".contest-stale").hidden`)
	p.click(".contest-stale-reload")
	p.waitFor(`document.querySelector(".contest-button-name").innerText === "Next year" && document.querySelector(".contest-stale").hidden`)
}
