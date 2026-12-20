package server

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The admin page's judges section: the judge PIN, New PIN, and the signed-in judges with their Sign out.

type judgesView struct {
	Pin      string
	SignedIn []judgeRow
}

type judgeRow struct {
	ID         string
	Name       string
	SignedInAt string
}

func newJudgesView(state contest.State) judgesView {
	view := judgesView{Pin: state.JudgePin}
	for _, judge := range contest.SignedInJudges(state) {
		view.SignedIn = append(view.SignedIn, judgeRow{
			ID:         judge.ID,
			Name:       judge.Name,
			SignedInAt: judge.SignedInAt.Local().Format(time.TimeOnly),
		})
	}
	return view
}

func newJudgePin() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func (h handlers) newPin(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doNewPin())
}

func (h handlers) doNewPin() error {
	state := h.Store.State()
	if state.Contest.Name == "" {
		return refuse("no_contest")
	}
	pin := newJudgePin()
	for pin == state.JudgePin {
		pin = newJudgePin()
	}
	_, err := h.Store.Record(contest.JudgePinSet{Pin: pin})
	return err
}

func (h handlers) signOutJudge(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doSignOutJudge(r.PathValue("id")))
}

func (h handlers) doSignOutJudge(id string) error {
	judge, ok := h.Store.State().Judges[id]
	if !ok || judge.SignedOut {
		return refuse("judge_unknown")
	}
	_, err := h.Store.Record(contest.JudgeSignedOut{JudgeID: id})
	return err
}
