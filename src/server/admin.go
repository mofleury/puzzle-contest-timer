package server

import (
	"slices"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func sortTeams(teams []contest.Team) {
	slices.SortFunc(teams, func(a, b contest.Team) int { return a.Number - b.Number })
}

func findRound(state contest.State, id string) *contest.Round {
	for i := range state.Rounds {
		if state.Rounds[i].ID == id {
			return &state.Rounds[i]
		}
	}
	return nil
}

func (h handlers) correctStart(f organizerForm) (outcome, error) {
	return outcome{}, f.Store.CorrectStart(f.PathValue("id"), f.FormValue("time"), strings.TrimSpace(f.FormValue("note")))
}
