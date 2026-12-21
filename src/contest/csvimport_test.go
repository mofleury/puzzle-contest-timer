package contest_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func importSetup() contest.Setup {
	setup := contest.Setup{
		Contest: contest.Contest{Name: "Day", Date: "2026-12-20"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200},
		},
	}
	setup = setup.WithTeam(101, "r1", "Anna")
	setup = setup.WithTeam(201, "r2", "Léa", "Marc")
	setup.Teams[1].Name = "Les deux"
	return setup
}

func importState(startedRounds ...string) contest.State {
	state := contest.State{}
	for _, id := range []string{"r1", "r2"} {
		round := contest.Round{ID: id}
		if slices.Contains(startedRounds, id) {
			round.StartedAt = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
		}
		state.Rounds = append(state.Rounds, round)
	}
	return state
}

func csvRow(line int, fields ...string) contest.ImportRow {
	return contest.ImportRow{Line: line, Number: fields[0], Round: fields[1], TeamName: fields[2], Participant: fields[3]}
}

func exportedRows(setup contest.Setup) []contest.ImportRow {
	var rows []contest.ImportRow
	for i, fields := range setup.ExportRows() {
		rows = append(rows, csvRow(i+2, fields...))
	}
	return rows
}

func refusedCodes(plan contest.ImportPlan) []string {
	var codes []string
	for _, r := range plan.Refused {
		codes = append(codes, r.Code+":"+r.Args["line"])
	}
	return codes
}

func TestAnExportImportedUnchangedChangesNothing(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanImport(setup, importState("r1"), exportedRows(setup))
	if len(plan.Refused) > 0 || !plan.Unchanged() || !reflect.DeepEqual(plan.Next, setup) {
		t.Errorf("plan %+v", plan)
	}
}

func TestTheExportIsOneRowPerParticipantByNumber(t *testing.T) {
	want := [][]string{{"101", "Solo", "", "Anna"}, {"201", "Duo", "Les deux", "Léa"}, {"201", "Duo", "Les deux", "Marc"}}
	if got := importSetup().ExportRows(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if got := (contest.Setup{}).ExportRows(); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestTheFileIsTheCompleteListAddedChangedAndRemoved(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState(), []contest.ImportRow{
		csvRow(2, "101", "solo", "", "Anna"),
		csvRow(3, "101", "solo", "", "Paul"),
		csvRow(4, "", "Solo", "", "Zoé"),
		csvRow(5, "", "Duo", "Les trois", "Max"),
		csvRow(6, "", "Duo", "Les trois", "Ida"),
	})
	if len(plan.Refused) > 0 {
		t.Fatal(plan.Refused)
	}
	if len(plan.Added) != 2 || plan.Added[0].Number != 102 || plan.Added[1].Number != 202 {
		t.Errorf("added %+v", plan.Added)
	}
	if len(plan.Changed) != 1 || plan.Changed[0].After.Members[1] != "Paul" {
		t.Errorf("changed %+v", plan.Changed)
	}
	if len(plan.Removed) != 1 || plan.Removed[0].Number != 201 {
		t.Errorf("removed %+v", plan.Removed)
	}
	if !reflect.DeepEqual(plan.NewParticipants, []string{"Paul", "Zoé", "Max", "Ida"}) {
		t.Errorf("new participants %v", plan.NewParticipants)
	}
	if len(plan.Next.Participants) != 7 {
		t.Errorf("the participants of a removed team stay: %+v", plan.Next.Participants)
	}
}

func TestANumberFreedByTheImportIsNotReusedByIt(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState(), []contest.ImportRow{csvRow(2, "", "Solo", "", "Zoé"), csvRow(3, "201", "Duo", "Les deux", "Léa"), csvRow(4, "201", "Duo", "Les deux", "Marc")})
	if len(plan.Refused) > 0 || plan.Added[0].Number != 102 {
		t.Errorf("%+v", plan)
	}
}

func TestEachLineBreakingARuleIsListed(t *testing.T) {
	tests := map[string]struct {
		rows []contest.ImportRow
		want []string
	}{
		"unknown round":          {[]contest.ImportRow{csvRow(2, "", "Trio", "", "A")}, []string{"csv_unknown_round:2"}},
		"bad number":             {[]contest.ImportRow{csvRow(2, "x", "Solo", "", "A"), csvRow(3, "0", "Solo", "", "B")}, []string{"csv_bad_number:2", "csv_bad_number:3"}},
		"missing participant":    {[]contest.ImportRow{csvRow(2, "9", "Solo", "", "")}, []string{"csv_missing_participant:2"}},
		"rows disagree":          {[]contest.ImportRow{csvRow(2, "9", "Solo", "", "A"), csvRow(3, "9", "Duo", "", "B")}, []string{"csv_conflict:3"}},
		"name disagrees":         {[]contest.ImportRow{csvRow(2, "9", "Solo", "X", "A"), csvRow(3, "9", "Solo", "", "B")}, []string{"csv_conflict:3"}},
		"twice in a team":        {[]contest.ImportRow{csvRow(2, "9", "Solo", "", "A"), csvRow(3, "9", "Solo", "", " a ")}, []string{"csv_participant_twice:3"}},
		"two teams of one round": {[]contest.ImportRow{csvRow(2, "9", "Solo", "", "A"), csvRow(3, "10", "Solo", "", "a")}, []string{"csv_participant_elsewhere:3"}},
		"no row":                 {nil, []string{"csv_empty:"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := refusedCodes(contest.PlanImport(importSetup(), importState(), test.rows)); !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestAStartedRoundsTeamIsNeitherRemovedNorMoved(t *testing.T) {
	setup := importSetup()
	removed := contest.PlanImport(setup, importState("r1"), []contest.ImportRow{csvRow(2, "201", "Duo", "Les deux", "Léa"), csvRow(3, "201", "Duo", "Les deux", "Marc")})
	if got := refusedCodes(removed); !reflect.DeepEqual(got, []string{"csv_team_removed:"}) || removed.Refused[0].Args["number"] != "101" {
		t.Errorf("removed: %v", got)
	}
	renumbered := contest.PlanImport(setup, importState("r1"), append(exportedRows(setup)[1:], csvRow(9, "102", "Solo", "", "Anna")))
	if got := refusedCodes(renumbered); !reflect.DeepEqual(got, []string{"csv_team_removed:"}) {
		t.Errorf("renumbered: %v", got)
	}
	moved := contest.PlanImport(setup, importState("r1"), []contest.ImportRow{csvRow(2, "101", "Duo", "", "Anna"), csvRow(3, "201", "Duo", "Les deux", "Léa"), csvRow(4, "201", "Duo", "Les deux", "Marc")})
	if got := refusedCodes(moved); !reflect.DeepEqual(got, []string{"csv_team_locked:2"}) {
		t.Errorf("moved: %v", got)
	}
}

func TestAStartedRoundsTeamChangesItsNameAndMembers(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState("r1"), []contest.ImportRow{csvRow(2, "101", "Solo", "Anna's team", "Anna"), csvRow(3, "101", "Solo", "Anna's team", "Paul"), csvRow(4, "201", "Duo", "Les deux", "Léa"), csvRow(5, "201", "Duo", "Les deux", "Marc")})
	if len(plan.Refused) > 0 || len(plan.Changed) != 1 || plan.Changed[0].After.Name != "Anna's team" {
		t.Errorf("%+v", plan)
	}
}
