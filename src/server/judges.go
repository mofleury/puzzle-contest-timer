package server

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The judge PIN and sign-out actions; the signed-in judges are listed on the live page.

func newJudgePin() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func (h handlers) newPin(w http.ResponseWriter, r *http.Request) {
	h.redirectSetup(w, r, h.doNewPin())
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
	h.redirectTo(w, r, "/live", h.doSignOutJudge(r.PathValue("id")))
}

func (h handlers) doSignOutJudge(id string) error {
	judge, ok := h.Store.State().Judges[id]
	if !ok || judge.SignedOut {
		return refuse("judge_unknown")
	}
	_, err := h.Store.Record(contest.JudgeSignedOut{JudgeID: id})
	return err
}
