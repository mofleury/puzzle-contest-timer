package contest

import "time"

// ToDo is what is left for the organizer to handle at a chosen moment, computed on every call, never stored. Every
// count of it counts lines, so that no two pages can disagree.
type ToDo struct {
	Lines []ToDoLine
}

// ToDoLine is either an open flag or, when Flag is nil, all of a round's teams with no result.
type ToDoLine struct {
	// RoundID is empty for an unknown number.
	RoundID  string
	Flag     *Flag
	NoResult []RankedTeam
}

type ToDoCount struct {
	Lines int
	Flags int
	// TeamsWithNoResult share a single line.
	TeamsWithNoResult int
}

// ToDoAt lists the unknown numbers first, then round by round each round's flags oldest first and its line of teams
// with no result: a new line lands at the end of its round's flags and the lines above it never move.
func ToDoAt(state State, now time.Time) ToDo {
	flags := Flags(state)
	toDo := ToDo{Lines: flagLines(flags, "")}
	for _, round := range state.Rounds {
		toDo.Lines = append(toDo.Lines, flagLines(flags, round.ID)...)
		if teams := teamsWithNoResult(state, round, flags, now); len(teams) > 0 {
			toDo.Lines = append(toDo.Lines, ToDoLine{RoundID: round.ID, NoResult: teams})
		}
	}
	return toDo
}

func (t ToDo) Total() int { return len(t.Lines) }

// InRound counts one round's lines, or those of the unknown numbers for an empty ID.
func (t ToDo) InRound(roundID string) ToDoCount {
	var count ToDoCount
	for _, line := range t.Lines {
		if line.RoundID != roundID {
			continue
		}
		count.Lines++
		if line.Flag != nil {
			count.Flags++
		}
		count.TeamsWithNoResult += len(line.NoResult)
	}
	return count
}

func flagLines(flags []Flag, roundID string) []ToDoLine {
	var lines []ToDoLine
	for i := range flags {
		if flags[i].RoundID == roundID {
			lines = append(lines, ToDoLine{RoundID: roundID, Flag: &flags[i]})
		}
	}
	return lines
}

// teamsWithNoResult are those the judges still have to count: neither a finish nor a count that counts, nor an open
// flag, once the round is over.
func teamsWithNoResult(state State, round Round, flags []Flag, now time.Time) []RankedTeam {
	if round.Stage(now) != StageOver {
		return nil
	}
	flagged := map[int]bool{}
	for _, f := range flags {
		flagged[f.Number] = true
	}
	var missing []RankedTeam
	for _, team := range Ranking(state, round.ID) {
		if !team.Finished && !team.Counted && !flagged[team.Number] {
			missing = append(missing, team)
		}
	}
	return missing
}
