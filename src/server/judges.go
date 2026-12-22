package server

import "github.com/mofleury/puzzle-contest-timer/contest"

// The judge PIN and sign-out actions of the judges and devices view.

func (h handlers) newPin(f organizerForm) (outcome, error) {
	state := f.Store.State()
	pin := contest.NewJudgePin()
	for pin == state.JudgePin {
		pin = contest.NewJudgePin()
	}
	_, err := f.Store.Record(contest.JudgePinSet{Pin: pin})
	return outcome{}, err
}

func (h handlers) signOutJudge(f organizerForm) (outcome, error) {
	id := f.PathValue("id")
	judge, ok := f.Store.State().Judges[id]
	if !ok || judge.SignedOut {
		return outcome{}, refuse("judge_unknown")
	}
	_, err := f.Store.Record(contest.JudgeSignedOut{JudgeID: id})
	return outcome{}, err
}
