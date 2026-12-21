package server_test

import (
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const otherContestNotice = `document.querySelector(".issues")?.innerText.includes("1 message d'un autre concours supprimé") === true`

func TestAnOutboxOfAnotherContestIsDeletedAtSignInAndNeverSent(t *testing.T) {
	depsA := apptest.NewDepsIn(t, t.TempDir())
	depsA.Timings = fastTimings()
	judgePageContest(t, depsA)
	laptop := apptest.StartServer(t, server.NewLocalNetworkRouter(depsA), depsA.Log)
	p := newPhoneAt(t, laptop.URL)
	p.signIn("Léa")

	laptop.Stop()
	p.recordFinish("2")
	p.waitFor(notSent(1))
	p.waitFor(unreachableLine)

	depsB := apptest.NewDepsIn(t, t.TempDir())
	depsB.Timings = fastTimings()
	judgePageContest(t, depsB)
	if depsA.Contests.Current().State().ContestID == depsB.Contests.Current().State().ContestID {
		t.Fatal("the two contests share an ID")
	}
	laptop.Start(server.NewLocalNetworkRouter(depsB), depsB.Log)
	p.click(`.top .pill.warn[data-act=send]`)
	p.waitFor(`document.querySelector(".issue [data-act=signin_again]") !== null`)
	p.click(`.issue [data-act=signin_again]`)
	p.waitFor(`document.querySelector("#signin-pin") !== null`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-pin"), judgePin))
	p.click(`.signin button[type=submit]`)

	p.waitFor(otherContestNotice)
	p.waitFor(`document.querySelector(".top .pill.warn") === null`)
	p.do(chromedp.Sleep(3 * depsA.Timings.JudgeRetry))
	if sent := judgeMessagesLogged(depsB); len(sent) != 0 {
		t.Errorf("the other contest's messages reached this contest's log: %v", sent)
	}
	p.open("")
	p.waitFor(`document.querySelector(".tabs") !== null`)
	p.tab("list")
	p.waitFor(`!document.body.innerText.includes("2 ·")`)
}
