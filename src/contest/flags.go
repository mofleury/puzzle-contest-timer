package contest

import (
	"cmp"
	"slices"
	"time"
)

// Flags are computed from the state on every call, never stored. A report has one flag at most: what keeps it out of the
// ranking comes before what only casts a doubt on it. The same assessment decides each team's counting
// finish or count, so the ranking applies each flag's provisional rule.

const (
	FlagDup         = "dup"
	FlagUnknown     = "unknown"
	FlagLate        = "late"
	FlagCounted     = "counted"
	FlagHasFinish   = "hasFinish"
	FlagEarly       = "early"
	FlagBeforeStart = "beforeStart"
	FlagUncertain   = "uncertain"
)

// Flag is an open flag on one finish or count, with what a phone needs to word it. Time is the report's finish time or
// phone count time; Elapsed is a finish's elapsed time. Start is the round's start and LimitEnd the end of its time
// limit, both zero while the round is not started. RoundID is empty for an unknown number.
type Flag struct {
	Code       string
	ReportKind string
	ReportID   string
	RoundID    string
	Number     int
	Judge      string
	Time       time.Time
	Elapsed    time.Duration
	TimeLimit  time.Duration
	Start      time.Time
	LimitEnd   time.Time
	Other      FlagOther
}

// FlagOther is the report that counts instead of the flagged one: the earlier finish for dup, the counting finish for
// hasFinish, the count that counts for counted. Pieces and Mode are a count's.
type FlagOther struct {
	ReportKind string
	ReportID   string
	Judge      string
	Time       time.Time
	Elapsed    time.Duration
	Pieces     int
	Mode       string
}

// Flags lists every open flag, by round, then report time, then report ID; unknown numbers come first, with no round.
func Flags(state State) []Flag {
	return assess(state).flags
}

func RoundFlags(state State, roundID string) []Flag {
	var flags []Flag
	for _, f := range Flags(state) {
		if f.RoundID == roundID {
			flags = append(flags, f)
		}
	}
	return flags
}

// FlagByReport gives the open flag of each flagged finish or count, by report ID.
func FlagByReport(state State) map[string]Flag {
	byReport := map[string]Flag{}
	for _, f := range Flags(state) {
		byReport[f.ReportID] = f
	}
	return byReport
}

// teamOutcome is what a team ranks with: its counting finish, else its counting count, else nothing.
type teamOutcome struct {
	finished     bool
	finish       Report
	lateAccepted bool
	counted      bool
	count        Report
}

type assessment struct {
	outcomes map[int]teamOutcome
	flags    []Flag
}

func assess(state State) assessment {
	a := assessment{outcomes: map[int]teamOutcome{}}
	teams := map[int]Team{}
	for _, t := range state.Teams {
		teams[t.Number] = t
	}
	rounds := map[string]Round{}
	for _, r := range state.Rounds {
		rounds[r.ID] = r
	}
	finishesByNumber := map[int][]Report{}
	for _, f := range LiveFinishes(state) {
		if _, known := teams[f.Number]; known {
			finishesByNumber[f.Number] = append(finishesByNumber[f.Number], f)
		} else {
			a.flags = append(a.flags, reportFlag(FlagUnknown, Round{}, f))
		}
	}
	countsByNumber := map[int][]Report{}
	for _, c := range LiveCounts(state) {
		if _, known := teams[c.Number]; known {
			countsByNumber[c.Number] = append(countsByNumber[c.Number], c)
		} else {
			a.flags = append(a.flags, reportFlag(FlagUnknown, Round{}, c))
		}
	}

	for _, team := range state.Teams {
		round := rounds[team.RoundID]
		var out teamOutcome
		var finishes []Report
		for _, f := range finishesByNumber[team.Number] {
			// Out of the ranking until decided: counted as 0:00:00 it would rank first, and it is always a mistake.
			if round.Started() && f.Time.Before(round.Start()) {
				a.flags = append(a.flags, reportFlag(FlagBeforeStart, round, f))
			} else {
				finishes = append(finishes, f)
			}
		}
		if len(finishes) > 0 {
			first := finishes[0]
			for _, f := range finishes[1:] {
				a.flags = append(a.flags, withOther(reportFlag(FlagDup, round, f), otherReport(round, first)))
			}
			late := round.Started() && Elapsed(round, first.Time) > round.TimeLimit
			if late && !first.Accepted {
				a.flags = append(a.flags, reportFlag(FlagLate, round, first))
			} else {
				out.finished, out.finish, out.lateAccepted = true, first, late
				if first.UncertainTime && !first.Accepted {
					a.flags = append(a.flags, reportFlag(FlagUncertain, round, first))
				}
			}
		}
		counts := countsByNumber[team.Number]
		if out.lateAccepted {
			// Accepting a late finish is the organizer's decision about the team: its counts are ignored unflagged.
		} else if out.finished {
			for _, c := range counts {
				a.flags = append(a.flags, withOther(reportFlag(FlagHasFinish, round, c), otherReport(round, out.finish)))
			}
		} else if len(counts) > 0 {
			chosen := countingCount(counts)
			if chosen.Judge != Organizer {
				for _, c := range counts {
					if c.ID != chosen.ID {
						a.flags = append(a.flags, withOther(reportFlag(FlagCounted, round, c), otherReport(round, chosen)))
					}
				}
			}
			early := round.Stage(chosen.Time) != StageOver
			if early && !chosen.Accepted {
				a.flags = append(a.flags, reportFlag(FlagEarly, round, chosen))
			}
			out.counted, out.count = true, chosen
		}
		a.outcomes[team.Number] = out
	}
	slices.SortFunc(a.flags, func(x, y Flag) int {
		return cmp.Or(cmp.Compare(x.RoundID, y.RoundID), x.Time.Compare(y.Time), cmp.Compare(x.ReportID, y.ReportID))
	})
	return a
}

// countingCount is the latest of the organizer's own counts if any, else the latest judge's count; counts come by
// phone time, ties by ID.
func countingCount(counts []Report) Report {
	chosen := counts[len(counts)-1]
	for _, c := range counts {
		if c.Judge == Organizer {
			chosen = c
		}
	}
	return chosen
}

func reportFlag(code string, round Round, r Report) Flag {
	f := Flag{Code: code, ReportKind: r.Kind, ReportID: r.ID, Number: r.Number, Judge: r.Judge, Time: r.Time}
	if r.Kind == ReportFinish {
		f.Elapsed = Elapsed(round, r.Time)
	}
	return withRound(f, round)
}

func withRound(f Flag, round Round) Flag {
	f.RoundID, f.TimeLimit = round.ID, round.TimeLimit
	f.Start, f.LimitEnd = round.Start(), round.LimitEnd()
	return f
}

func withOther(f Flag, other FlagOther) Flag {
	f.Other = other
	return f
}

func otherReport(round Round, r Report) FlagOther {
	other := FlagOther{ReportKind: r.Kind, ReportID: r.ID, Judge: r.Judge, Time: r.Time, Pieces: r.Pieces, Mode: r.Mode}
	if r.Kind == ReportFinish {
		other.Elapsed = Elapsed(round, r.Time)
	}
	return other
}
