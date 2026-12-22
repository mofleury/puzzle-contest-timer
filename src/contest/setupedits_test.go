package contest_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
)

func saveTeam(t *testing.T, setup contest.Setup, edit contest.TeamEdit) (contest.Setup, contest.TeamSetup) {
	t.Helper()
	before := setup.Clone()
	next, number, err := setup.SaveTeam(edit)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(setup, before) {
		t.Errorf("the setup saved from changed: %+v, was %+v", setup, before)
	}
	return next, *team(&next, number)
}

// In importSetup, Anna, Bob, Léa and Marc are p1 to p4; Solo (r1) has teams 101 and 102, Duo (r2) team 201.

func TestANewTeamGetsTheTypedNumberElseItsRoundsNext(t *testing.T) {
	for typed, want := range map[string]int{"": 202, "7": 7} {
		next, saved := saveTeam(t, importSetup(), contest.TeamEdit{Number: &typed, RoundID: new("r2"), Name: "New", MemberIDs: []string{"p1", "p2", "p1"}})
		if !reflect.DeepEqual(saved, contest.TeamSetup{Number: want, RoundID: "r2", Name: "New", MemberIDs: []string{"p1", "p2"}}) || len(next.Teams) != 4 {
			t.Errorf("typed %q: %+v, %d teams", typed, saved, len(next.Teams))
		}
	}
}

func TestATeamKeepsTheNumberAndRoundLeftOut(t *testing.T) {
	next, saved := saveTeam(t, importSetup(), contest.TeamEdit{Saved: 201, Name: "Trio", MemberIDs: []string{"p4", "p3", "p1"}})
	if !reflect.DeepEqual(saved, contest.TeamSetup{Number: 201, RoundID: "r2", Name: "Trio", MemberIDs: []string{"p4", "p3", "p1"}}) || len(next.Teams) != 3 {
		t.Errorf("%+v, %d teams", saved, len(next.Teams))
	}
	_, saved = saveTeam(t, importSetup(), contest.TeamEdit{Saved: 102, Number: new("150"), RoundID: new("r2"), MemberIDs: []string{"p2"}})
	if !reflect.DeepEqual(saved, contest.TeamSetup{Number: 150, RoundID: "r2", MemberIDs: []string{"p2"}}) {
		t.Errorf("%+v", saved)
	}
}

func TestATeamThatCannotBeSavedIsRefused(t *testing.T) {
	for name, test := range map[string]struct {
		edit contest.TeamEdit
		want string
	}{
		"no such team":           {contest.TeamEdit{Saved: 999, Number: new("x")}, "team_unknown"},
		"number not a number":    {contest.TeamEdit{Number: new("x"), RoundID: new("r1")}, "team_number"},
		"number zero":            {contest.TeamEdit{Number: new("0"), RoundID: new("r1")}, "team_number"},
		"a saved number emptied": {contest.TeamEdit{Saved: 101, Number: new("")}, "team_number"},
		"no such participant":    {contest.TeamEdit{Saved: 101, MemberIDs: []string{"p1", "p99"}}, "participant_unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			next, _, err := importSetup().SaveTeam(test.edit)
			assertRefusal(t, name, err, test.want)
			if !reflect.DeepEqual(next, importSetup()) {
				t.Errorf("setup %+v", next)
			}
		})
	}
}

func TestATeamNameIsSavedWithoutExtraSpaces(t *testing.T) {
	_, saved := saveTeam(t, importSetup(), contest.TeamEdit{Saved: 201, Name: "  Les \t deux  ", MemberIDs: []string{"p3", "p4"}})
	if saved.Name != "Les deux" {
		t.Errorf("name %q", saved.Name)
	}
}

func TestARoundIsDeletedWithItsTeamsButNotItsParticipants(t *testing.T) {
	setup := importSetup()
	next, round, err := setup.DeleteRound("r1")
	if err != nil || round.Name != "Solo" {
		t.Fatal(round, err)
	}
	if len(next.Rounds) != 1 || next.Rounds[0].ID != "r2" || len(next.Teams) != 1 || next.Teams[0].Number != 201 || len(next.Participants) != 4 {
		t.Errorf("next %+v", next)
	}
	if !reflect.DeepEqual(setup, importSetup()) {
		t.Errorf("the setup deleted from changed: %+v", setup)
	}
	_, _, err = setup.DeleteRound("r9")
	assertRefusal(t, "an unknown round", err, "round_unknown")
}

func TestAParticipantIsDeletedOnlyWhenInNoTeam(t *testing.T) {
	setup := importSetup()
	setup.Participants = slices.Insert(setup.Participants, 1, contest.Participant{ID: "p9", Name: "Noé"})
	next, participant, err := setup.DeleteParticipant("p9")
	if err != nil || participant.Name != "Noé" || !reflect.DeepEqual(next, importSetup()) {
		t.Errorf("deleted %+v, %v, next %+v", participant, err, next)
	}
	if len(setup.Participants) != 5 || setup.Participants[1].ID != "p9" {
		t.Errorf("the setup deleted from changed: %+v", setup.Participants)
	}
	_, _, err = setup.DeleteParticipant("p4")
	assertRefusal(t, "a team's participant", err, "participant_in_team")
	_, _, err = setup.DeleteParticipant("p99")
	assertRefusal(t, "an unknown participant", err, "participant_unknown")
}

func TestCleanName(t *testing.T) {
	for name, want := range map[string]string{"": "", " \t": "", "Anna": "Anna", "  Anna   Marie\u00a0 Martin ": "Anna Marie Martin"} {
		if got := contest.CleanName(name); got != want {
			t.Errorf("%q gives %q, want %q", name, got, want)
		}
	}
}

// spacedSetup is importSetup as an earlier version could save it: extra spaces in the names of Marc, who is also
// alone in team 103, and of team 201.
func spacedSetup() contest.Setup {
	setup := contesttest.WithTeam(importSetup(), 103, "r1", "Marc")
	setup.Participants[3].Name = " Marc  Petit"
	setup.Teams[2].Name = "Les  deux "
	return setup
}

func TestNamesSavedWithExtraSpacesAreCleanedByAnImportThatShowsIt(t *testing.T) {
	for name, member := range map[string]string{"as exported": " Marc  Petit", "clean": "Marc Petit", "in another case": "MARC  petit"} {
		t.Run(name, func(t *testing.T) {
			setup := spacedSetup()
			plan := contest.PlanImport(setup, importState("r1", "r2"), []contest.ImportRow{
				csvRow(2, "Duo", "Les  deux", member), csvRow(3, "Duo", "Les deux", "Léa"),
				csvRow(4, "Solo", "", "Anna"), csvRow(5, "Solo", "", "Bob"), csvRow(6, "Solo", "", member),
			})
			want := spacedSetup()
			want.Participants[3].Name = "Marc Petit"
			want.Teams[2].Name = "Les deux"
			if len(plan.Refused) > 0 || !reflect.DeepEqual(plan.Next, want) {
				t.Errorf("refused %v, next\n got %+v\nwant %+v", plan.Refused, plan.Next, want)
			}
			wantChanged := []contest.TeamChange{
				{Before: contest.TeamView{Number: 201, Round: "Duo", Name: "Les  deux ", Members: []string{"Léa", " Marc  Petit"}},
					After: contest.TeamView{Number: 201, Round: "Duo", Name: "Les deux", Members: []string{"Léa", "Marc Petit"}}},
				{Before: contest.TeamView{Number: 103, Round: "Solo", Members: []string{" Marc  Petit"}},
					After: contest.TeamView{Number: 103, Round: "Solo", Members: []string{"Marc Petit"}}},
			}
			if !reflect.DeepEqual(plan.Changed, wantChanged) || len(plan.Added)+len(plan.Removed)+len(plan.NewParticipants)+len(plan.RemovedParticipants) > 0 {
				t.Errorf("plan %+v", plan)
			}
		})
	}
}

func TestImportedNamesAreSavedWithoutExtraSpaces(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState(), []contest.ImportRow{csvRow(2, "Duo", "The  new", "Zoé   Blanc"), csvRow(3, "Duo", "The new", "Paul")})
	if len(plan.Refused) > 0 || !reflect.DeepEqual(plan.NewParticipants, []string{"Zoé Blanc", "Paul"}) || len(plan.Next.Teams) != 1 ||
		plan.Next.Teams[0].Name != "The new" || plan.Next.Participants[0].Name != "Zoé Blanc" {
		t.Errorf("plan %+v", plan)
	}
}

func TestTheImportsFindARoundSavedWithExtraSpaces(t *testing.T) {
	setup := importSetup()
	setup.Rounds[1].Name = "Duo  final"
	teams := contest.PlanImport(setup, importState("r1", "r2"), exportedRows(setup))
	rounds := contest.PlanRoundsImport(setup, importState("r1", "r2"), exportedRoundRows(setup))
	if len(teams.Refused)+len(rounds.Refused) > 0 || !teams.Unchanged() || !rounds.Unchanged() || rounds.Next.Rounds[1].Name != "Duo  final" {
		t.Errorf("teams %+v\nrounds %+v", teams, rounds)
	}
}

func TestOpeningAContestKeepsTheNamesSaved(t *testing.T) {
	dir := t.TempDir()
	setSetup(t, openStore(t, dir, func() time.Time { return t0 }), spacedSetup())
	reopened := openStore(t, dir, func() time.Time { return t0 }).Setup()
	reopened.ContestID = ""
	if !reflect.DeepEqual(reopened, spacedSetup()) {
		t.Errorf("setup %+v", reopened)
	}
}
