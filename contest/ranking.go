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
	Elapsed      time.Duration
	Counted      bool
	PiecesPlaced int
	FinishID     string
	CountID      string
}

// Ranking lists a round's teams: finishers by elapsed time, then counted non-finishers by pieces placed, then the
// unranked by number. Equal values share a rank (1, 2, 2, 4).
func Ranking(state State, roundID string) []RankedTeam {
	var round Round
	for _, r := range state.Rounds {
		if r.ID == roundID {
			round = r
		}
	}
	finishByNumber := map[int]Finish{}
	for _, f := range LiveFinishes(state) {
		if _, taken := finishByNumber[f.Number]; !taken {
			finishByNumber[f.Number] = f
		}
	}
	countByNumber := map[int]Count{}
	for _, c := range state.Counts {
		latest, ok := countByNumber[c.Number]
		if !ok || c.CountedAt.After(latest.CountedAt) || (c.CountedAt.Equal(latest.CountedAt) && c.ID > latest.ID) {
			countByNumber[c.Number] = c
		}
	}

	var finishers, counted, unranked []RankedTeam
	for _, team := range state.Teams {
		if team.RoundID != roundID {
			continue
		}
		row := RankedTeam{Number: team.Number, Names: team.Names}
		if f, ok := finishByNumber[team.Number]; ok {
			row.Finished, row.Elapsed, row.FinishID = true, Elapsed(round, f), f.FinishID
			finishers = append(finishers, row)
		} else if c, ok := countByNumber[team.Number]; ok {
			row.Counted, row.PiecesPlaced, row.CountID = true, c.PiecesPlaced(round.PieceTotal), c.ID
			counted = append(counted, row)
		} else {
			unranked = append(unranked, row)
		}
	}
	slices.SortFunc(finishers, func(a, b RankedTeam) int {
		return cmp.Or(cmp.Compare(a.Elapsed, b.Elapsed), cmp.Compare(a.Number, b.Number))
	})
	slices.SortFunc(counted, func(a, b RankedTeam) int {
		return cmp.Or(cmp.Compare(b.PiecesPlaced, a.PiecesPlaced), cmp.Compare(a.Number, b.Number))
	})
	slices.SortFunc(unranked, func(a, b RankedTeam) int { return cmp.Compare(a.Number, b.Number) })

	for i := range finishers {
		finishers[i].Rank = i + 1
		if i > 0 && finishers[i].Elapsed == finishers[i-1].Elapsed {
			finishers[i].Rank = finishers[i-1].Rank
		}
	}
	for i := range counted {
		counted[i].Rank = len(finishers) + i + 1
		if i > 0 && counted[i].PiecesPlaced == counted[i-1].PiecesPlaced {
			counted[i].Rank = counted[i-1].Rank
		}
	}
	return slices.Concat(finishers, counted, unranked)
}
