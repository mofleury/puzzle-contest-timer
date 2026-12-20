package contest

import (
	"cmp"
	"slices"
	"time"
)

// RankedTeam is one row of a round's ranking. Rank 0 is unranked.
type RankedTeam struct {
	Rank         int
	Number       int
	Names        string
	Finished     bool
	LateAccepted bool
	Elapsed      time.Duration
	Counted      bool
	PiecesPlaced int
	FinishID     string
	CountID      string
}

// Ranking lists a round's teams under the flags' provisional rules: finishers within the time limit by elapsed time,
// then accepted late finishers by elapsed time, then counted non-finishers by pieces placed, then the unranked by
// number. Equal values share a rank (1, 2, 2, 4).
func Ranking(state State, roundID string) []RankedTeam {
	var round Round
	for _, r := range state.Rounds {
		if r.ID == roundID {
			round = r
		}
	}
	outcomes := assess(state).outcomes

	var onTime, late, counted, unranked []RankedTeam
	for _, team := range state.Teams {
		if team.RoundID != roundID {
			continue
		}
		row := RankedTeam{Number: team.Number, Names: team.Names}
		out := outcomes[team.Number]
		switch {
		case out.finished:
			row.Finished, row.LateAccepted, row.Elapsed, row.FinishID = true, out.lateAccepted, Elapsed(round, out.finish), out.finish.FinishID
			if out.lateAccepted {
				late = append(late, row)
			} else {
				onTime = append(onTime, row)
			}
		case out.counted:
			row.Counted, row.PiecesPlaced, row.CountID = true, out.count.PiecesPlaced(round.PieceTotal), out.count.ID
			counted = append(counted, row)
		default:
			unranked = append(unranked, row)
		}
	}
	byElapsed := func(a, b RankedTeam) int {
		return cmp.Or(cmp.Compare(a.Elapsed, b.Elapsed), cmp.Compare(a.Number, b.Number))
	}
	slices.SortFunc(onTime, byElapsed)
	slices.SortFunc(late, byElapsed)
	slices.SortFunc(counted, func(a, b RankedTeam) int {
		return cmp.Or(cmp.Compare(b.PiecesPlaced, a.PiecesPlaced), cmp.Compare(a.Number, b.Number))
	})
	slices.SortFunc(unranked, func(a, b RankedTeam) int { return cmp.Compare(a.Number, b.Number) })

	sameElapsed := func(a, b RankedTeam) bool { return a.Elapsed == b.Elapsed }
	assignRanks(onTime, 0, sameElapsed)
	assignRanks(late, len(onTime), sameElapsed)
	assignRanks(counted, len(onTime)+len(late), func(a, b RankedTeam) bool { return a.PiecesPlaced == b.PiecesPlaced })
	return slices.Concat(onTime, late, counted, unranked)
}

func assignRanks(rows []RankedTeam, ranked int, tied func(a, b RankedTeam) bool) {
	for i := range rows {
		rows[i].Rank = ranked + i + 1
		if i > 0 && tied(rows[i], rows[i-1]) {
			rows[i].Rank = rows[i-1].Rank
		}
	}
}
