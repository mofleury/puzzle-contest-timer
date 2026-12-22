package contest_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
)

func importSetup() contest.Setup {
	setup := contest.Setup{
		Contest: contest.Contest{Name: "Day"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200},
		},
	}
	setup = contesttest.WithTeam(setup, 101, "r1", "Anna")
	setup = contesttest.WithTeam(setup, 102, "r1", "Bob")
	setup = contesttest.WithTeam(setup, 201, "r2", "Léa", "Marc")
	setup.Teams[2].Name = "Les deux"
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
	return contest.ImportRow{Line: line, Round: fields[0], TeamName: fields[1], Participant: fields[2]}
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

func numbers(teams []contest.TeamView) []int {
	var numbers []int
	for _, team := range teams {
		numbers = append(numbers, team.Number)
	}
	return numbers
}

func TestAnExportImportedUnchangedChangesNothing(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanImport(setup, importState("r1", "r2"), exportedRows(setup))
	if len(plan.Refused) > 0 || !plan.Unchanged() || !reflect.DeepEqual(plan.Next, setup) {
		t.Errorf("plan %+v", plan)
	}
}

func TestTheExportIsOneRowPerParticipantByNumberWithoutTheNumber(t *testing.T) {
	want := [][]string{{"Solo", "", "Anna"}, {"Solo", "", "Bob"}, {"Duo", "Les deux", "Léa"}, {"Duo", "Les deux", "Marc"}}
	if got := importSetup().ExportRows(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if got := (contest.Setup{}).ExportRows(); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestTheFileIsTheCompleteListOfTeamsAndParticipants(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState(), []contest.ImportRow{
		csvRow(2, "solo", "", "Anna"),
		csvRow(3, "Solo", "", "Zoé"),
		csvRow(4, "Duo", "les deux", "Léa"),
		csvRow(5, "Duo", "LES DEUX", "Paul"),
		csvRow(6, "Duo", "Les trois", "Max"),
		csvRow(7, "Duo", "Les trois", "Ida"),
	})
	if len(plan.Refused) > 0 {
		t.Fatal(plan.Refused)
	}
	if got := numbers(plan.Added); !reflect.DeepEqual(got, []int{103, 202}) {
		t.Errorf("added %v, want new numbers in the round's hundreds, 102 not given again", got)
	}
	if len(plan.Changed) != 1 || plan.Changed[0].After.Number != 201 || plan.Changed[0].After.Name != "les deux" ||
		!reflect.DeepEqual(plan.Changed[0].After.Members, []string{"Léa", "Paul"}) {
		t.Errorf("changed %+v", plan.Changed)
	}
	if got := numbers(plan.Removed); !reflect.DeepEqual(got, []int{102}) {
		t.Errorf("removed %v", got)
	}
	if !reflect.DeepEqual(plan.NewParticipants, []string{"Zoé", "Paul", "Max", "Ida"}) {
		t.Errorf("new participants %v", plan.NewParticipants)
	}
	if !reflect.DeepEqual(plan.RemovedParticipants, []string{"Bob", "Marc"}) {
		t.Errorf("removed participants %v", plan.RemovedParticipants)
	}
	if len(plan.Next.Participants) != 6 {
		t.Errorf("participants %+v", plan.Next.Participants)
	}
}

func TestAParticipantInNoTeamBeforeTheImportIsRemovedToo(t *testing.T) {
	setup := importSetup()
	setup.Participants = append(setup.Participants, contest.Participant{ID: "p9", Name: "Noé"})
	plan := contest.PlanImport(setup, importState(), exportedRows(setup))
	if !reflect.DeepEqual(plan.RemovedParticipants, []string{"Noé"}) || plan.Unchanged() {
		t.Errorf("%+v", plan)
	}
}

func TestATeamIsFoundByItsRoundAndNameOrItsOnlyParticipant(t *testing.T) {
	tests := map[string]struct {
		rows           []contest.ImportRow
		removed, added []int
	}{
		"team renamed":      {[]contest.ImportRow{csvRow(4, "Duo", "Les 2", "Léa"), csvRow(5, "Duo", "Les 2", "Marc")}, []int{201}, []int{202}},
		"team of one named": {[]contest.ImportRow{csvRow(4, "Duo", "Les deux", "Léa"), csvRow(5, "Duo", "Les deux", "Marc"), csvRow(6, "Solo", "Bob's", "Bob")}, []int{102}, []int{103}},
		"team moved":        {[]contest.ImportRow{csvRow(4, "Duo", "Les deux", "Léa"), csvRow(5, "Duo", "Les deux", "Marc"), csvRow(6, "Duo", "", "Bob")}, []int{102}, []int{202}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			rows := append([]contest.ImportRow{csvRow(2, "Solo", "", "Anna")}, test.rows...)
			if name == "team renamed" {
				rows = append(rows, csvRow(6, "Solo", "", "Bob"))
			}
			plan := contest.PlanImport(importSetup(), importState(), rows)
			if len(plan.Refused) > 0 || !reflect.DeepEqual(numbers(plan.Removed), test.removed) || !reflect.DeepEqual(numbers(plan.Added), test.added) {
				t.Errorf("removed %v, added %v, refused %v", numbers(plan.Removed), numbers(plan.Added), plan.Refused)
			}
		})
	}
}

func TestEachLineBreakingARuleIsListed(t *testing.T) {
	tests := map[string]struct {
		rows []contest.ImportRow
		want []string
	}{
		"unknown round":          {[]contest.ImportRow{csvRow(2, "Trio", "", "A")}, []string{"csv_unknown_round:2"}},
		"missing participant":    {[]contest.ImportRow{csvRow(2, "Solo", "X", ""), csvRow(3, "Solo", "", "")}, []string{"csv_missing_participant:2", "csv_missing_participant:3"}},
		"twice in a team":        {[]contest.ImportRow{csvRow(2, "Duo", "X", "A"), csvRow(3, "Duo", "x", " a ")}, []string{"csv_participant_twice:3"}},
		"two teams of one round": {[]contest.ImportRow{csvRow(2, "Solo", "", "A"), csvRow(3, "Solo", "X", "a")}, []string{"csv_participant_elsewhere:3"}},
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

func TestAStartedRoundsTeamIsNeitherRemovedRenamedNorMoved(t *testing.T) {
	setup := importSetup()
	duo := exportedRows(setup)[2:]
	tests := map[string][]contest.ImportRow{
		"removed": duo,
		"renamed": append(slices.Clone(duo), csvRow(6, "Solo", "Anna's", "Anna"), csvRow(7, "Solo", "", "Bob")),
		"moved":   append(slices.Clone(duo), csvRow(6, "Duo", "", "Anna"), csvRow(7, "Solo", "", "Bob")),
	}
	for name, rows := range tests {
		t.Run(name, func(t *testing.T) {
			plan := contest.PlanImport(setup, importState("r1"), rows)
			if got := refusedCodes(plan); len(got) == 0 || got[0] != "csv_team_removed:" {
				t.Fatalf("got %v", got)
			}
			if args := plan.Refused[0].Args; args["number"] != "101" || args["team"] != "Anna" || args["round"] != "Solo" {
				t.Errorf("args %v", args)
			}
		})
	}
}

func TestATeamMissingFromAStartedRoundIsListedWithTheLinesRefused(t *testing.T) {
	rows := append(exportedRows(importSetup())[1:], csvRow(9, "Trio", "", "Zoé"))
	if got := refusedCodes(contest.PlanImport(importSetup(), importState("r1"), rows)); !reflect.DeepEqual(got, []string{"csv_unknown_round:9", "csv_team_removed:"}) {
		t.Errorf("got %v", got)
	}
}

func TestAStartedRoundsTeamChangesItsMembersAndGainsTeams(t *testing.T) {
	plan := contest.PlanImport(importSetup(), importState("r2"), []contest.ImportRow{
		csvRow(2, "Solo", "", "Anna"), csvRow(3, "Solo", "", "Bob"),
		csvRow(4, "Duo", "LES DEUX", "Léa"), csvRow(5, "Duo", "LES DEUX", "Paul"),
		csvRow(6, "Duo", "", "Anna"),
	})
	if len(plan.Refused) > 0 || len(plan.Changed) != 1 || plan.Changed[0].After.Name != "LES DEUX" || !reflect.DeepEqual(numbers(plan.Added), []int{202}) {
		t.Errorf("%+v", plan)
	}
}
