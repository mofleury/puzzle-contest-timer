package contest_test

import (
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func usedSet(numbers ...int) func(int) bool {
	used := map[int]bool{}
	for _, n := range numbers {
		used[n] = true
	}
	return func(n int) bool { return used[n] }
}

func numbersFrom(from, to int) []int {
	var numbers []int
	for n := from; n <= to; n++ {
		numbers = append(numbers, n)
	}
	return numbers
}

func TestAutoNumberUsesTheRoundsHundreds(t *testing.T) {
	for name, test := range map[string]struct {
		position int
		used     []int
		want     int
	}{
		"first round, empty":               {1, nil, 101},
		"second round, empty":              {2, nil, 201},
		"another round's numbers ignored":  {2, numbersFrom(101, 150), 201},
		"a taken number skipped":           {1, []int{101, 102, 104}, 103},
		"n99 is the last of the hundreds":  {3, numbersFrom(301, 398), 399},
		"past 99, the late additions":      {2, numbersFrom(201, 299), 1201},
		"a taken late addition skipped":    {2, append(numbersFrom(201, 299), 1201), 1202},
		"round 11 among round 1's late":    {11, []int{1101}, 1102},
		"both ranges full, after the last": {1, append(numbersFrom(101, 199), numbersFrom(1101, 1199)...), 1200},
		"small numbers by hand ignored":    {1, []int{1, 2, 3}, 101},
	} {
		t.Run(name, func(t *testing.T) {
			if got := contest.AutoNumber(test.position, usedSet(test.used...)); got != test.want {
				t.Errorf("got %d, want %d", got, test.want)
			}
		})
	}
}

func TestNextNumberTakesTheRoundsPositionInCreationOrder(t *testing.T) {
	setup := contest.Setup{
		Rounds: []contest.RoundSetup{{ID: "r7"}, {ID: "r2"}},
		Teams:  []contest.TeamSetup{{Number: 201, RoundID: "r2"}, {Number: 101, RoundID: "r7"}},
	}
	if got := setup.NextNumber("r2"); got != 202 {
		t.Errorf("second round: got %d, want 202", got)
	}
	if got := setup.NextNumber("r7"); got != 102 {
		t.Errorf("first round: got %d, want 102", got)
	}
}
