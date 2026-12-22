package contest

import (
	"slices"
	"strconv"
)

// The setup edits that carry a rule of their own. Each gives the next Setup and leaves the one it is called on as it
// is; saving goes through Store.ChangeSetup, which stays the judge of what every setup must respect.

// TeamEdit is a team as the organizer sends it: a nil field was left out, and keeps the saved team's value.
type TeamEdit struct {
	// Saved is the number of the team to change, 0 to add one.
	Saved int
	// Number is as typed; empty gives a new team the next number of its round.
	Number    *string
	RoundID   *string
	Name      string
	MemberIDs []string
}

// SaveTeam adds or changes a team, and gives the number it ends up with.
func (s Setup) SaveTeam(edit TeamEdit) (Setup, int, error) {
	next := s.clone()
	i := -1
	var team TeamSetup
	if edit.Saved != 0 {
		if i = slices.IndexFunc(next.Teams, func(t TeamSetup) bool { return t.Number == edit.Saved }); i < 0 {
			return s, 0, refuse("team_unknown")
		}
		team = next.Teams[i]
	}
	if edit.RoundID != nil {
		team.RoundID = *edit.RoundID
	}
	if edit.Number != nil {
		number, err := strconv.Atoi(*edit.Number)
		switch {
		case *edit.Number == "" && i < 0:
			number = next.NextNumber(team.RoundID)
		case err != nil || number <= 0:
			return s, 0, refuse("team_number")
		}
		team.Number = number
	}
	team.Name = CleanName(edit.Name)
	team.MemberIDs = nil
	for _, id := range edit.MemberIDs {
		if _, err := next.ParticipantIndex(id); err != nil {
			return s, 0, err
		}
		if !slices.Contains(team.MemberIDs, id) {
			team.MemberIDs = append(team.MemberIDs, id)
		}
	}
	if i < 0 {
		next.Teams = append(next.Teams, team)
	} else {
		next.Teams[i] = team
	}
	return next, team.Number, nil
}

// DeleteRound removes a round with its teams, whose participants stay, and gives the round removed.
func (s Setup) DeleteRound(id string) (Setup, RoundSetup, error) {
	i, err := s.RoundIndex(id)
	if err != nil {
		return s, RoundSetup{}, err
	}
	next := s.clone()
	next.Rounds = slices.Delete(next.Rounds, i, i+1)
	next.Teams = slices.DeleteFunc(next.Teams, func(team TeamSetup) bool { return team.RoundID == id })
	return next, s.Rounds[i], nil
}

// DeleteParticipant removes a participant who is in no team, and gives the participant removed.
func (s Setup) DeleteParticipant(id string) (Setup, Participant, error) {
	i, err := s.ParticipantIndex(id)
	if err != nil {
		return s, Participant{}, err
	}
	participant := s.Participants[i]
	if slices.ContainsFunc(s.Teams, func(team TeamSetup) bool { return slices.Contains(team.MemberIDs, id) }) {
		return s, Participant{}, refuse("participant_in_team", "name", participant.Name)
	}
	next := s.clone()
	next.Participants = slices.Delete(next.Participants, i, i+1)
	return next, participant, nil
}

// RoundIndex is the round's place in Rounds, or the refusal of an unknown round.
func (s Setup) RoundIndex(id string) (int, error) {
	i := slices.IndexFunc(s.Rounds, func(round RoundSetup) bool { return round.ID == id })
	if i < 0 {
		return 0, refuse("round_unknown")
	}
	return i, nil
}

// ParticipantIndex is the participant's place in Participants, or the refusal of an unknown participant.
func (s Setup) ParticipantIndex(id string) (int, error) {
	i := slices.IndexFunc(s.Participants, func(p Participant) bool { return p.ID == id })
	if i < 0 {
		return 0, refuse("participant_unknown")
	}
	return i, nil
}
