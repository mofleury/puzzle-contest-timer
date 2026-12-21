package contest

import "slices"

// AutoNumber is the number a new team of the round at position (1 for the first round) gets: the smallest unused of
// n01-n99, then of 1n01-1n99. Past those, best effort: the smallest unused number above them.
func AutoNumber(position int, used func(int) bool) int {
	for _, base := range []int{position * 100, 1000 + position*100} {
		for n := base + 1; n <= base+99; n++ {
			if !used(n) {
				return n
			}
		}
	}
	n := 1000 + position*100 + 100
	for used(n) {
		n++
	}
	return n
}

// RoundPosition is the round's place in creation order, from 1; 0 for no such round.
func (s Setup) RoundPosition(id string) int {
	return slices.IndexFunc(s.Rounds, func(r RoundSetup) bool { return r.ID == id }) + 1
}

// NextNumber is AutoNumber for the round, given the numbers the setup's teams have.
func (s Setup) NextNumber(roundID string) int {
	return AutoNumber(s.RoundPosition(roundID), s.NumberUsed)
}

func (s Setup) NumberUsed(number int) bool {
	return slices.ContainsFunc(s.Teams, func(t TeamSetup) bool { return t.Number == number })
}

func (s Setup) Clone() Setup { return s.clone() }
