package contest

import (
	"slices"
	"time"
)

// RoundShown is a round as the page asking to start it showed it. IDs are used again once a round is deleted, so the
// name tells whether it is still that round; an empty one is not checked.
type RoundShown struct{ ID, Name string }

type NotStartedReason string

const (
	NotStartedAlready NotStartedReason = "already"
	NotStartedGone    NotStartedReason = "gone"
	NotStartedRenamed NotStartedReason = "renamed"
)

// NotStarted is a round StartRounds left as it was. Now is that round as it is, empty when it is gone.
type NotStarted struct {
	Shown  RoundShown
	Reason NotStartedReason
	Now    Round
}

// StartRounds starts the rounds at one same instant, all or none on error, but for those that cannot start any more:
// it gives these back and starts the others.
func (s *Store) StartRounds(shown []RoundShown) ([]NotStarted, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var starts []Payload
	var left []NotStarted
	for i, asked := range shown {
		if slices.ContainsFunc(shown[:i], func(r RoundShown) bool { return r.ID == asked.ID }) {
			continue
		}
		round, found := s.state.round(asked.ID)
		switch {
		case !found:
			left = append(left, NotStarted{Shown: asked, Reason: NotStartedGone})
		case asked.Name != "" && asked.Name != round.Name:
			left = append(left, NotStarted{Shown: asked, Reason: NotStartedRenamed, Now: round})
		case round.Started():
			left = append(left, NotStarted{Shown: asked, Reason: NotStartedAlready, Now: round})
		default:
			starts = append(starts, RoundStarted{RoundID: round.ID})
		}
	}
	if len(starts) == 0 {
		return left, nil
	}
	if _, err := s.recordAll(starts); err != nil {
		return nil, err
	}
	return left, nil
}

// SharedParticipant is a participant with a team in several rounds not over.
type SharedParticipant struct {
	Name     string
	RoundIDs []string
}

// SharedParticipants lists who cannot play all their rounds if these run at the same time.
func (s *Store) SharedParticipants(at time.Time) []SharedParticipant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	roundsOf := map[string][]string{}
	for _, round := range s.state.Rounds {
		if round.Stage(at) == StageOver {
			continue
		}
		for _, team := range s.setup.Teams {
			if team.RoundID != round.ID {
				continue
			}
			for _, id := range team.MemberIDs {
				roundsOf[id] = append(roundsOf[id], round.ID)
			}
		}
	}
	var shared []SharedParticipant
	for _, participant := range s.setup.Participants {
		if rounds := roundsOf[participant.ID]; len(rounds) > 1 {
			shared = append(shared, SharedParticipant{Name: participant.Name, RoundIDs: rounds})
		}
	}
	return shared
}
