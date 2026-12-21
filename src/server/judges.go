package server

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The judge PIN and sign-out actions of the judges and devices view.

func newJudgePin() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func (h handlers) newPin(w http.ResponseWriter, r *http.Request) {
	h.redirectTo(w, r, "/judges", h.doNewPin())
}

func (h handlers) doNewPin() error {
	store := h.Contests.Current()
	state := store.State()
	if state.Contest.Name == "" {
		return refuse("no_contest")
	}
	pin := newJudgePin()
	for pin == state.JudgePin {
		pin = newJudgePin()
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
