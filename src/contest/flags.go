package contest

import (
	"cmp"
	"slices"
	"time"
)

// Flags are computed from the state on every call, never stored. The same assessment decides each team's counting
// finish or count, so the ranking applies each flag's provisional rule.

const (
	FlagDup         = "dup"
	FlagUnknown     = "unknown"
	FlagLate        = "late"
	FlagCounted     = "counted"
	FlagHasFinish   = "hasFinish"
	FlagEarly       = "early"
	FlagBeforeStart = "beforeStart"
)

const (
	ItemFinish = "finish"
	ItemCount  = "count"
)

// Flag is an open flag on one finish or count, with what a phone needs to word it. Time is the item's finish time or
// phone count time; Elapsed is a finish's elapsed time. Start is the round's start and LimitEnd its start plus its time
// limit, both zero while the round is not started. RoundID is empty for an unknown number.
type Flag struct {
	Code      string
	Item      string
	ItemID    string
	RoundID   string
	Number    int
	Judge     string
	Time      time.Time
	Elapsed   time.Duration
	TimeLimit time.Duration
	Start     time.Time
	LimitEnd  time.Time
	Other     FlagOther
}

// FlagOther is the item that counts instead of the flagged one: the earlier finish for dup, the counting finish for
// hasFinish, the count that counts for counted. Pieces and Mode are a count's.
type FlagOther struct {
	Item    string
	ItemID  string
	Judge   string
	Time    time.Time
	Elapsed time.Duration
	Pieces  int
	Mode    string
}

// Flags lists every open flag, by round, then item time, then item ID; unknown numbers come first, with no round.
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

// FlagByItem gives the open flag of each flagged finish or count, by item ID.
func FlagByItem(state State) map[string]Flag {
	byItem := map[string]Flag{}
	for _, f := range Flags(state) {
		byItem[f.ItemID] = f
	}
	return byItem
}

// teamOutcome is what a team ranks with: its counting finish, else its counting count, else nothing.
type teamOutcome struct {
	finished     bool
	finish       Finish
	lateAccepted bool
	counted      bool
	count        Count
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
	finishesByNumber := map[int][]Finish{}
	for _, f := range LiveFinishes(state) {
		if _, known := teams[f.CurrentNumber()]; known {
			finishesByNumber[f.CurrentNumber()] = append(finishesByNumber[f.CurrentNumber()], f)
		} else {
			a.flags = append(a.flags, finishFlag(FlagUnknown, Round{}, f))
		}
	}
	countsByNumber := map[int][]Count{}
	for _, c := range LiveCounts(state) {
		if _, known := teams[c.Number]; known {
			countsByNumber[c.Number] = append(countsByNumber[c.Number], c)
		} else {
			a.flags = append(a.flags, countFlag(FlagUnknown, Round{}, c))
		}
	}
	accepted := func(itemID string) bool { return state.Decisions[itemID].Accepted.Value }

	for _, team := range state.Teams {
		round := rounds[team.RoundID]
		var out teamOutcome
		var finishes []Finish
		for _, f := range finishesByNumber[team.Number] {
			// Out of the ranking until decided: counted as 0:00:00 it would rank first, and it is always a mistake.
			if round.Started() && f.Time().Before(round.Start()) {
				a.flags = append(a.flags, finishFlag(FlagBeforeStart, round, f))
			} else {
				finishes = append(finishes, f)
			}
		}
		if len(finishes) > 0 {
			first := finishes[0]
			for _, f := range finishes[1:] {
				a.flags = append(a.flags, withOther(finishFlag(FlagDup, round, f), finishOther(round, first)))
			}
			late := round.Started() && Elapsed(round, first) > round.TimeLimit
			if late && !accepted(first.FinishID) {
				a.flags = append(a.flags, finishFlag(FlagLate, round, first))
			} else {
				out.finished, out.finish, out.lateAccepted = true, first, late
			}
		}
		counts := countsByNumber[team.Number]
		if out.lateAccepted {
			// Accepting a late finish is the organizer's decision about the team: its counts are ignored unflagged.
		} else if out.finished {
			for _, c := range counts {
				a.flags = append(a.flags, withOther(countFlag(FlagHasFinish, round, c), finishOther(round, out.finish)))
			}
		} else if len(counts) > 0 {
			chosen := countingCount(counts)
			if chosen.Judge != Organizer {
				for _, c := range counts {
					if c.ID != chosen.ID {
						a.flags = append(a.flags, withOther(countFlag(FlagCounted, round, c), countOther(chosen)))
					}
				}
			}
			early := !round.Started() || chosen.CountedAt.Before(round.Start().Add(round.TimeLimit))
			if early && !accepted(chosen.ID) {
				a.flags = append(a.flags, countFlag(FlagEarly, round, chosen))
			}
			out.counted, out.count = true, chosen
		}
		a.outcomes[team.Number] = out
	}
	slices.SortFunc(a.flags, func(x, y Flag) int {
		return cmp.Or(cmp.Compare(x.RoundID, y.RoundID), x.Time.Compare(y.Time), cmp.Compare(x.ItemID, y.ItemID))
	})
	return a
}

// countingCount is the latest of the organizer's own counts if any, else the latest judge's count; counts come by
// phone time, ties by ID.
func countingCount(counts []Count) Count {
	chosen := counts[len(counts)-1]
	for _, c := range counts {
		if c.Judge == Organizer {
			chosen = c
		}
	}
	return chosen
}

func finishFlag(code string, round Round, f Finish) Flag {
	return withRound(Flag{
		Code: code, Item: ItemFinish, ItemID: f.FinishID, Number: f.CurrentNumber(), Judge: f.Judge, Time: f.Time(),
		Elapsed: Elapsed(round, f),
	}, round)
}

func countFlag(code string, round Round, c Count) Flag {
	return withRound(Flag{Code: code, Item: ItemCount, ItemID: c.ID, Number: c.Number, Judge: c.Judge, Time: c.CountedAt}, round)
}

func withRound(f Flag, round Round) Flag {
	f.RoundID, f.TimeLimit = round.ID, round.TimeLimit
	if round.Started() {
		f.Start, f.LimitEnd = round.Start(), round.Start().Add(round.TimeLimit)
	}
	return f
}

func withOther(f Flag, other FlagOther) Flag {
	f.Other = other
	return f
}

func finishOther(round Round, f Finish) FlagOther {
	return FlagOther{Item: ItemFinish, ItemID: f.FinishID, Judge: f.Judge, Time: f.Time(), Elapsed: Elapsed(round, f)}
}

func countOther(c Count) FlagOther {
	return FlagOther{Item: ItemCount, ItemID: c.ID, Judge: c.Judge, Time: c.CountedAt, Pieces: c.Pieces, Mode: c.Mode}
}
