package server_test

import (
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const otherPin = "515151"

const signedInAgain = `location.hash === "" && document.querySelector(".tabs") !== null`

func TestScanningAnotherContestsQRCodeSignsInThereWithTheSameName(t *testing.T) {
	depsA := apptest.NewDepsIn(t, t.TempDir())
	depsA.Timings = fastTimings()
	judgePageContest(t, depsA)
	laptop := apptest.StartServer(t, server.NewLocalNetworkRouter(depsA), depsA.Log)
	p := newPhoneAt(t, laptop.URL)
	p.signIn("Léa")
	laptop.Stop()
	p.recordFinish("2")
	p.waitFor(notSent(1))

	depsB := apptest.NewDepsIn(t, t.TempDir())
	depsB.Timings = fastTimings()
	judgePageContest(t, depsB)
	record(t, depsB, contest.JudgePinSet{Pin: otherPin})
	laptop.Start(server.NewLocalNetworkRouter(depsB), depsB.Log)

	p.open("#pin=" + otherPin)
	p.waitFor(signedInAgain)
	p.waitFor(otherContestNotice)
	judges := contest.SignedInJudges(depsB.Contests.Current().State())
	if len(judges) != 1 || judges[0].Name != "Léa" {
		t.Fatalf("signed-in judges of the new contest %+v, want Léa", judges)
	}
	p.recordFinish("3")
	p.waitItem("3 ·", "envoyé")
	if sent := judgeMessagesLogged(depsB); len(sent) != 1 {
		t.Errorf("messages logged by the new contest %v, want only the finish of 3", sent)
	}
}

func TestANewPinInTheQRCodeOpenedInTheSameTabSignsInAgain(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.run(`location.hash = "pin=` + judgePin + `"`)
	p.waitFor(signedInAgain)
	if n := len(contest.SignedInJudges(deps.Contests.Current().State())); n != 1 {
		t.Fatalf("%d sign-ins after the same QR code, want 1", n)
	}

	record(t, deps, contest.JudgePinSet{Pin: otherPin})
	p.run(`location.hash = "pin=` + otherPin + `"`)
	p.waitFor(signedInAgain)
	judges := contest.SignedInJudges(deps.Contests.Current().State())
	if len(judges) != 2 || judges[0].Name != "Léa" || judges[1].Name != "Léa" {
		t.Fatalf("signed-in judges %+v, want Léa twice", judges)
	}
	p.recordFinish("1")
	p.waitItem("1 ·", "envoyé")
}
