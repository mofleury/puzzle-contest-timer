// Package contesttest builds the setups tests run on.
package contesttest

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// WithTeam saves a new team as the setup page does, its members found by name, adding the participants no one has yet.
// A team of one has no team name; a team of several, which must have one, is named after its members. It panics when
// the team is refused, so that fixtures need no test at hand.
func WithTeam(setup contest.Setup, number int, roundID string, memberNames ...string) contest.Setup {
	setup = setup.Clone()
	edit := contest.TeamEdit{Number: new(strconv.Itoa(number)), RoundID: &roundID}
	if len(memberNames) > 1 {
		edit.Name = strings.Join(memberNames, ", ")
	}
	for _, name := range memberNames {
		i := slices.IndexFunc(setup.Participants, func(p contest.Participant) bool { return contest.SameName(p.Name, name) })
		if i < 0 {
			i = len(setup.Participants)
			setup.Participants = append(setup.Participants, contest.Participant{ID: setup.NewParticipantID(), Name: contest.CleanName(name)})
		}
		edit.MemberIDs = append(edit.MemberIDs, setup.Participants[i].ID)
	}
	next, _, err := setup.SaveTeam(edit)
	if err != nil {
		panic(err)
	}
	return next
}
