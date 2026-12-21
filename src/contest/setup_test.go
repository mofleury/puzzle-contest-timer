package contest_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// twoRounds is the test setup plus round r2, Duo, with team 3; r1 has started, r2 has not.
func twoRounds(t *testing.T) *contest.Store {
	t.Helper()
	store := openStore(t, t.TempDir(), func() time.Time { return t0 })
	setup := testSetup()
	setup.Rounds = append(setup.Rounds, contest.RoundSetup{ID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200})
	setSetup(t, store, setup.WithTeam(3, "r2", "Léa", "Marc"))
	if _, err := store.Record(contest.RoundStarted{RoundID: "r1"}); err != nil {
		t.Fatal(err)
	}
	return store
}

func assertRefused(t *testing.T, store *contest.Store, wantCode string, change func(*contest.Setup)) {
	t.Helper()
	before := store.State()
	_, err := store.ChangeSetup(func(s contest.Setup) (contest.Setup, error) { change(&s); return s, nil })
	var refusal contest.Refusal
	if !errors.As(err, &refusal) || refusal.Code != wantCode {
		t.Errorf("got %v, want refusal %s", err, wantCode)
	}
	assertState(t, store.State(), before)
}

func assertAccepted(t *testing.T, store *contest.Store, change func(*contest.Setup)) contest.State {
	t.Helper()
	state, err := store.ChangeSetup(func(s contest.Setup) (contest.Setup, error) { change(&s); return s, nil })
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	assertState(t, store.State(), state)
	return state
}

func team(s *contest.Setup, number int) *contest.TeamSetup {
	for i := range s.Teams {
		if s.Teams[i].Number == number {
			return &s.Teams[i]
		}
	}
	panic("no such team")
}

func without(s *contest.Setup, number int) {
	for i := range s.Teams {
		if s.Teams[i].Number == number {
			s.Teams = append(s.Teams[:i], s.Teams[i+1:]...)
			return
		}
	}
}

func TestAStartedRoundKeepsEverythingButItsName(t *testing.T) {
	store := twoRounds(t)
	assertRefused(t, store, "round_locked", func(s *contest.Setup) { s.Rounds[0].PieceTotal = 400 })
	assertRefused(t, store, "round_locked", func(s *contest.Setup) { s.Rounds[0].TimeLimitSeconds = 60 })
	assertRefused(t, store, "round_locked", func(s *contest.Setup) {
		s.Rounds = s.Rounds[1:]
		without(s, 1)
		without(s, 2)
	})
	state := assertAccepted(t, store, func(s *contest.Setup) { s.Rounds[0].Name = "Solo (morning)" })
	if !state.Rounds[0].Started() || state.Rounds[0].Name != "Solo (morning)" {
		t.Errorf("round %+v", state.Rounds[0])
	}
}

func TestARoundNotStartedChangesOrGoesWithItsTeams(t *testing.T) {
	store := twoRounds(t)
	assertAccepted(t, store, func(s *contest.Setup) { s.Rounds[1].PieceTotal = 1500; s.Rounds[1].TimeLimitSeconds = 60 })
	state := assertAccepted(t, store, func(s *contest.Setup) { s.Rounds = s.Rounds[:1]; without(s, 3) })
	if len(state.Rounds) != 1 || len(state.Teams) != 2 {
		t.Errorf("state %+v", state)
	}
}

func TestATeamOfAStartedRoundKeepsItsNumberAndRoundAndStays(t *testing.T) {
	store := twoRounds(t)
	assertRefused(t, store, "team_locked", func(s *contest.Setup) { team(s, 1).Number = 9 })
	assertRefused(t, store, "team_locked", func(s *contest.Setup) { team(s, 1).RoundID = "r2" })
	assertRefused(t, store, "team_locked", func(s *contest.Setup) { without(s, 1) })
}

func TestATeamOfAStartedRoundChangesItsMembersAndName(t *testing.T) {
	store := twoRounds(t)
	state := assertAccepted(t, store, func(s *contest.Setup) {
		paul := team(s, 2).MemberIDs[0]
		team(s, 2).MemberIDs = []string{paul}
		team(s, 2).Name = "The Puzzlers"
	})
	if got := state.Teams[1]; got.Name != "The Puzzlers" || !reflect.DeepEqual(got.Members, []string{"Paul"}) {
		t.Errorf("team 2 %+v", got)
	}
}

func TestATeamIsAddedEvenWhileItsRoundRuns(t *testing.T) {
	store := twoRounds(t)
	state, err := store.ChangeSetup(func(s contest.Setup) (contest.Setup, error) { return s.WithTeam(4, "r1", "Noé"), nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Teams) != 4 || state.Teams[3].Name != "Noé" {
		t.Errorf("teams %+v", state.Teams)
	}
}

func TestATeamOfARoundNotStartedChangesOrGoes(t *testing.T) {
	store := twoRounds(t)
	assertAccepted(t, store, func(s *contest.Setup) { team(s, 3).Number = 30 })
	state := assertAccepted(t, store, func(s *contest.Setup) { without(s, 30) })
	if len(state.Teams) != 2 {
		t.Errorf("teams %+v", state.Teams)
	}
}

func TestATeamMovedIntoAStartedRoundIsLockedThere(t *testing.T) {
	store := twoRounds(t)
	assertAccepted(t, store, func(s *contest.Setup) { team(s, 3).RoundID = "r1" })
	assertRefused(t, store, "team_locked", func(s *contest.Setup) { without(s, 3) })
}

func TestEverySetupKeepsItsOwnRules(t *testing.T) {
	store := twoRounds(t)
	for _, c := range []struct {
		code   string
		change func(*contest.Setup)
	}{
		{"contest_name", func(s *contest.Setup) { s.Contest.Name = "" }},
		{"round_name", func(s *contest.Setup) { s.Rounds[1].Name = " " }},
		{"round_name_used", func(s *contest.Setup) { s.Rounds[1].Name = "solo" }},
		{"round_pieces", func(s *contest.Setup) { s.Rounds[1].PieceTotal = 0 }},
		{"round_time_limit", func(s *contest.Setup) { s.Rounds[1].TimeLimitSeconds = 0 }},
		{"participant_name", func(s *contest.Setup) { s.Participants[0].Name = "" }},
		{"participant_name_used", func(s *contest.Setup) { s.Participants[1].Name = " ANNA " }},
		{"team_number", func(s *contest.Setup) { team(s, 3).Number = 0 }},
		{"team_number_used", func(s *contest.Setup) { team(s, 3).Number = 1 }},
		{"team_round", func(s *contest.Setup) { team(s, 3).RoundID = "r9" }},
		{"team_names", func(s *contest.Setup) { team(s, 3).MemberIDs = nil }},
		{"participant_twice", func(s *contest.Setup) { *s = s.WithTeam(4, "r1", "anna") }},
		{"team_name_required", func(s *contest.Setup) { team(s, 3).Name = " " }},
		{"team_name_used", func(s *contest.Setup) { team(s, 1).Name = " paul,  ZOÉ" }},
	} {
		t.Run(c.code, func(t *testing.T) { assertRefused(t, store, c.code, c.change) })
	}
}

func TestATeamNameIsUniqueWithinItsRoundOnly(t *testing.T) {
	store := twoRounds(t)
	assertAccepted(t, store, func(s *contest.Setup) { team(s, 3).Name = "Paul, Zoé" })
}

func TestABrokenReferenceIsAnErrorNotARefusal(t *testing.T) {
	store := twoRounds(t)
	_, err := store.ChangeSetup(func(s contest.Setup) (contest.Setup, error) {
		team(&s, 3).MemberIDs = []string{"p99"}
		return s, nil
	})
	var refusal contest.Refusal
	if err == nil || errors.As(err, &refusal) {
		t.Errorf("got %v, want an error that is not a refusal", err)
	}
}

func TestWithTeamFindsParticipantsByNameIgnoringCaseAndSpaces(t *testing.T) {
	setup := testSetup().WithTeam(3, "r1", "  zoé ", "Léa")
	if len(setup.Participants) != 4 || setup.Participants[3].Name != "Léa" {
		t.Errorf("participants %+v", setup.Participants)
	}
	if got := contest.Build(setup, nil).Teams[2].Members; !reflect.DeepEqual(got, []string{"Zoé", "Léa"}) {
		t.Errorf("members %v, want the participant already known as Zoé", got)
	}
}

func TestNothingChangesWhenTheSetupCannotBeSaved(t *testing.T) {
	store, err := contest.Open(failingLog{}, nil, failingSaver{}, nil, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.ChangeSetup(func(contest.Setup) (contest.Setup, error) { return testSetup(), nil }); err == nil {
		t.Fatal("ChangeSetup succeeded without saving")
	}
	assertState(t, store.State(), contest.State{})
	if !reflect.DeepEqual(store.Setup(), contest.Setup{}) {
		t.Errorf("setup %+v", store.Setup())
	}
}

func TestAChangeCannotReachTheStoredSetup(t *testing.T) {
	store := twoRounds(t)
	var kept contest.Setup
	assertAccepted(t, store, func(s *contest.Setup) { kept = *s })
	kept.Teams[0].MemberIDs[0] = "p2"
	kept.Rounds[0].Name = "Changed"
	if stored := store.Setup(); stored.Teams[0].MemberIDs[0] != "p1" || stored.Rounds[0].Name != "Solo" {
		t.Errorf("setup changed from outside the store: %+v", stored)
	}
}
