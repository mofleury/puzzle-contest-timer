package contest

import (
	"slices"
	"strconv"
	"strings"
)

// The rounds CSV import is a plan like the teams': the whole list of rounds in the file, matched by name, and the
// next Setup it makes. A name is the key, so a rename reads as a round deleted and another added.

// RoundRow is a line of the rounds file, its fields as typed (trimmed).
type RoundRow struct {
	Line                           int
	Name, Pieces, TimeLimitMinutes string
}

// RoundView is a round as the preview shows it; TeamCount is its teams before the import.
type RoundView struct {
	Name             string
	PieceTotal       int
	TimeLimitMinutes int
	TeamCount        int
}

type RoundChange struct{ Before, After RoundView }

// RoundsPlan is what a rounds import does. With Refused not empty, Next and the lists are not to be used.
type RoundsPlan struct {
	Next      Setup
	Added     []RoundView
	Changed   []RoundChange
	Removed   []RoundView
	Reordered bool
	Refused   []Refusal
}

func (p RoundsPlan) Unchanged() bool {
	return len(p.Added)+len(p.Changed)+len(p.Removed) == 0 && !p.Reordered
}

// TeamsRemoved counts the teams deleted with the removed rounds.
func (p RoundsPlan) TeamsRemoved() int {
	count := 0
	for _, round := range p.Removed {
		count += round.TeamCount
	}
	return count
}

// PlanRoundsImport checks the rows against the setup and the rounds that have started (state), and builds the setup
// the file asks for: its rounds in the file's order, the teams of the rounds it leaves out deleted.
func PlanRoundsImport(setup Setup, state State, rows []RoundRow) RoundsPlan {
	var plan RoundsPlan
	started := map[string]bool{}
	for _, round := range state.Rounds {
		started[round.ID] = round.Started()
	}
	if len(rows) == 0 {
		plan.Refused = append(plan.Refused, refuse("csv_rounds_empty"))
		return plan
	}

	next := setup.clone()
	var rounds []RoundSetup
	kept := map[string]bool{}
	firstLine := map[string]int{}
	for _, row := range rows {
		line := strconv.Itoa(row.Line)
		key := strings.ToLower(row.Name)
		old, known := setup.roundByName(row.Name)
		bad := true
		switch other, twice := firstLine[key]; {
		case row.Name == "":
			plan.Refused = append(plan.Refused, refuse("csv_round_name_missing", "line", line))
		case twice:
			plan.Refused = append(plan.Refused, refuse("csv_round_twice", "line", line, "round", row.Name, "other", strconv.Itoa(other)))
		default:
			bad = false
			firstLine[key] = row.Line
			kept[old.ID] = known
		}
		pieces, err := strconv.Atoi(row.Pieces)
		if err != nil || pieces <= 0 {
			plan.Refused = append(plan.Refused, refuse("csv_bad_pieces", "line", line))
			bad = true
		}
		minutes, err := strconv.Atoi(row.TimeLimitMinutes)
		if err != nil || minutes <= 0 {
			plan.Refused = append(plan.Refused, refuse("csv_bad_time_limit", "line", line))
			bad = true
		}
		if bad {
			continue
		}
		round := RoundSetup{ID: old.ID, Name: row.Name, PieceTotal: pieces, TimeLimitSeconds: minutes * 60}
		switch {
		case !known:
			round.ID = setup.newRoundIDBeside(rounds)
			rounds = append(rounds, round)
			plan.Added = append(plan.Added, setup.roundView(round))
		case started[old.ID] && (round.PieceTotal != old.PieceTotal || round.TimeLimitSeconds != old.TimeLimitSeconds):
			plan.Refused = append(plan.Refused, refuse("csv_round_locked", "line", line, "round", old.Name))
		default:
			rounds = append(rounds, round)
			if round != old {
				plan.Changed = append(plan.Changed, RoundChange{Before: setup.roundView(old), After: setup.roundView(round)})
			}
		}
	}
	for _, old := range setup.Rounds {
		if kept[old.ID] {
			continue
		}
		if started[old.ID] {
			plan.Refused = append(plan.Refused, refuse("csv_round_removed", "round", old.Name))
			continue
		}
		plan.Removed = append(plan.Removed, setup.roundView(old))
		next, _, _ = next.DeleteRound(old.ID)
	}
	if len(plan.Refused) > 0 {
		return plan
	}
	next.Rounds = rounds
	var keptBefore, keptAfter []string
	for _, round := range setup.Rounds {
		if kept[round.ID] {
			keptBefore = append(keptBefore, round.ID)
		}
	}
	for _, round := range next.Rounds {
		if kept[round.ID] {
			keptAfter = append(keptAfter, round.ID)
		}
	}
	plan.Reordered = !slices.Equal(keptBefore, keptAfter)
	plan.Next = next
	return plan
}

// newRoundIDBeside is an ID that no round of the setup has, even one the file leaves out, nor any of the file's rounds
// read so far.
func (s Setup) newRoundIDBeside(rounds []RoundSetup) string {
	return newID("r", len(rounds), func(id string) bool {
		_, used := s.round(id)
		return used || slices.ContainsFunc(rounds, func(r RoundSetup) bool { return r.ID == id })
	})
}

func (s Setup) roundView(round RoundSetup) RoundView {
	return RoundView{Name: round.Name, PieceTotal: round.PieceTotal, TimeLimitMinutes: round.TimeLimitSeconds / 60,
		TeamCount: len(slices.DeleteFunc(slices.Clone(s.Teams), func(t TeamSetup) bool { return t.RoundID != round.ID }))}
}

// ExportRoundRows is the setup's rounds as CSV rows (round, pieces, time limit in minutes), in their order.
func (s Setup) ExportRoundRows() [][]string {
	var rows [][]string
	for _, round := range s.Rounds {
		rows = append(rows, []string{round.Name, strconv.Itoa(round.PieceTotal), strconv.Itoa(round.TimeLimitSeconds / 60)})
	}
	return rows
}
