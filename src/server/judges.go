package server

import (
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The judge PIN and sign-out actions of the judges and devices view.

func (h handlers) newPin(w http.ResponseWriter, r *http.Request) {
	h.redirectTo(w, r, "/judges", h.doNewPin())
}

func (h handlers) doNewPin() error {
	store := h.Contests.Current()
	state := store.State()
	pin := contest.NewJudgePin()
	for pin == state.JudgePin {
		pin = contest.NewJudgePin()
	}
	_, err := store.Record(contest.JudgePinSet{Pin: pin})
	return err
}

func (h handlers) signOutJudge(w http.ResponseWriter, r *http.Request) {
	h.redirectTo(w, r, "/judges", h.doSignOutJudge(r.PathValue("id")))
}

func (h handlers) doSignOutJudge(id string) error {
	store := h.Contests.Current()
	judge, ok := store.State().Judges[id]
	if !ok || judge.SignedOut {
		return refuse("judge_unknown")
	}
	_, err := store.Record(contest.JudgeSignedOut{JudgeID: id})
	return err
}
