package contest_test

import (
	"slices"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func roundRow(line int, name, pieces, minutes string) contest.RoundRow {
	return contest.RoundRow{Line: line, Name: name, Pieces: pieces, TimeLimitMinutes: minutes}
}

func exportedRoundRows(setup contest.Setup) []contest.RoundRow {
	var rows []contest.RoundRow
	for i, fields := range setup.ExportRoundRows() {
		rows = append(rows, roundRow(i+2, fields[0], fields[1], fields[2]))
	}
	return rows
}

func roundsRefused(plan contest.RoundsPlan) []string {
	var codes []string
	for _, r := range plan.Refused {
		codes = append(codes, r.Code+":"+r.Args["line"])
	}
	return codes
}

func assertRoundsRefused(t *testing.T, plan contest.RoundsPlan, want ...string) {
	t.Helper()
	if got := roundsRefused(plan); !slices.Equal(got, want) {
		t.Errorf("refused %q, want %q", got, want)
	}
}

func TestRoundsExportedThenImportedChangeNothing(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState("r1"), exportedRoundRows(setup))
	assertRoundsRefused(t, plan)
	if !plan.Unchanged() {
		t.Errorf("plan %+v, want unchanged", plan)
	}
	if want := [][]string{{"Solo", "500", "90"}, {"Duo", "1000", "120"}}; !slices.EqualFunc(setup.ExportRoundRows(), want, slices.Equal) {
		t.Errorf("export %q", setup.ExportRoundRows())
	}
}

func TestRoundsImportUpdatesAddsAndReordersByName(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState(), []contest.RoundRow{
		roundRow(2, "Trio", "750", "100"),
		roundRow(3, "duo", "1000", "150"),
		roundRow(4, "Solo", "500", "90"),
	})
	assertRoundsRefused(t, plan)
	want := []contest.RoundSetup{
		{ID: "r3", Name: "Trio", PieceTotal: 750, TimeLimitSeconds: 6000},
		{ID: "r2", Name: "duo", PieceTotal: 1000, TimeLimitSeconds: 9000},
		{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
	}
	if !slices.Equal(plan.Next.Rounds, want) {
		t.Errorf("rounds %+v, want %+v", plan.Next.Rounds, want)
	}
	if len(plan.Added) != 1 || plan.Added[0].Name != "Trio" || len(plan.Changed) != 1 || plan.Changed[0].After.TimeLimitMinutes != 150 || !plan.Reordered {
		t.Errorf("plan %+v", plan)
	}
	if len(plan.Next.Teams) != 2 {
		t.Errorf("teams %+v, want both kept", plan.Next.Teams)
	}
}

func TestRoundsImportGivesAnAddedRoundAnIDNoKeptRoundHas(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState(), []contest.RoundRow{
		roundRow(2, "New", "100", "10"),
		roundRow(3, "Other", "100", "10"),
		roundRow(4, "Solo", "500", "90"),
		roundRow(5, "Duo", "1000", "120"),
	})
	assertRoundsRefused(t, plan)
	var ids []string
	for _, round := range plan.Next.Rounds {
		ids = append(ids, round.ID)
	}
	if want := []string{"r3", "r4", "r1", "r2"}; !slices.Equal(ids, want) {
		t.Errorf("IDs %q, want %q", ids, want)
	}
}

func TestRoundsImportOnlyReorderingIsAChange(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState(), []contest.RoundRow{roundRow(2, "Duo", "1000", "120"), roundRow(3, "Solo", "500", "90")})
	if plan.Unchanged() || !plan.Reordered {
		t.Errorf("plan %+v, want reordered", plan)
	}
}

func TestRoundsImportDeletesAMissingRoundWithItsTeamsButNotItsParticipants(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState(), []contest.RoundRow{roundRow(2, "Solo", "500", "90")})
	assertRoundsRefused(t, plan)
	if len(plan.Removed) != 1 || plan.Removed[0].Name != "Duo" || plan.Removed[0].TeamCount != 1 || plan.TeamsRemoved() != 1 {
		t.Errorf("removed %+v", plan.Removed)
	}
	if len(plan.Next.Teams) != 1 || plan.Next.Teams[0].Number != 101 || len(plan.Next.Participants) != 3 {
		t.Errorf("next %+v", plan.Next)
	}
}

func TestRoundsImportRefusesEveryBadLineAtOnce(t *testing.T) {
	setup := importSetup()
	plan := contest.PlanRoundsImport(setup, importState(), []contest.RoundRow{
		roundRow(2, "", "500", "90"),
		roundRow(3, "Solo", "many", "90"),
		roundRow(4, "Duo", "1000", "0"),
		roundRow(5, "SOLO", "500", "90"),
		roundRow(6, "Trio", "-3", "1.5"),
	})
	assertRoundsRefused(t, plan,
		"csv_round_name_missing:2", "csv_bad_pieces:3", "csv_bad_time_limit:4", "csv_round_twice:5", "csv_bad_pieces:6", "csv_bad_time_limit:6")
	if plan.Refused[3].Args["other"] != "3" {
		t.Errorf("twice refers to line %q, want 3", plan.Refused[3].Args["other"])
	}
}

func TestRoundsImportRefusesAnEmptyFile(t *testing.T) {
	assertRoundsRefused(t, contest.PlanRoundsImport(importSetup(), importState(), nil), "csv_rounds_empty:")
}

func TestRoundsImportKeepsAStartedRoundsPiecesTimeLimitAndPresence(t *testing.T) {
	setup := importSetup()
	state := importState("r1", "r2")

	renamed := contest.PlanRoundsImport(setup, state, []contest.RoundRow{roundRow(2, "solo", "500", "90"), roundRow(3, "Duo", "1000", "120")})
	assertRoundsRefused(t, renamed)
	if len(renamed.Changed) != 1 || renamed.Next.Rounds[0].Name != "solo" {
		t.Errorf("a started round's name change: %+v", renamed)
	}

	plan := contest.PlanRoundsImport(setup, state, []contest.RoundRow{roundRow(2, "Solo", "501", "90"), roundRow(3, "Trio", "750", "100")})
	assertRoundsRefused(t, plan, "csv_round_locked:2", "csv_round_removed:")
	if plan.Refused[1].Args["round"] != "Duo" {
		t.Errorf("removed refusal names %q", plan.Refused[1].Args["round"])
	}

	badLine := contest.PlanRoundsImport(setup, state, []contest.RoundRow{roundRow(2, "Solo", "x", "90"), roundRow(3, "Duo", "1000", "120")})
	assertRoundsRefused(t, badLine, "csv_bad_pieces:2")
}
