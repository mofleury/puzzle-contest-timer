package contest_test

import (
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
)

// night gives a moment of the night from 20 to 21 December, on the laptop's clock.
func night(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, time.Local)
}

// storeOfTheNight is a store whose round r1, of teams 1 and 2 and 3 h long, starts at start, unless zero; round r2, of
// team 3, never does. The clock it gives can be moved.
func storeOfTheNight(t *testing.T, start time.Time) (*contest.Store, *time.Time) {
	t.Helper()
	clock := start
	store := openStore(t, t.TempDir(), func() time.Time { return clock })
	setup := testSetup()
	setup.Rounds[0].TimeLimitSeconds = 3 * 3600
	setup.Rounds = append(setup.Rounds, contest.RoundSetup{ID: "r2", Name: "Duo", PieceTotal: 500, TimeLimitSeconds: 3600})
	setSetup(t, store, contesttest.WithTeam(setup, 3, "r2", "Max"))
	recordIn(t, store, contest.RoundStarted{RoundID: "r1"})
	return store, &clock
}

func TestACorrectedFinishTimeIsOnTheDayClosestToItsReference(t *testing.T) {
	start := night(20, 22, 0)
	for _, test := range []struct {
		name             string
		number           int
		tapped, recorded time.Time
		typed            string
		want             time.Time
	}{
		{"back over midnight", 1, night(21, 0, 2), night(21, 0, 2), "23:58:00", night(20, 23, 58)},
		{"forward over midnight", 1, night(20, 23, 58), night(20, 23, 58), "00:10:00", night(21, 0, 10)},
		{"before the start", 1, night(20, 23, 0), night(20, 23, 0), "21:50", night(20, 21, 50)},
		{"sent the next afternoon", 1, night(21, 0, 5), night(21, 15, 0), "23:58:00", night(20, 23, 58)},
		{"a phone set to a wrong date", 1, night(12, 0, 5), night(21, 0, 5), "00:10:00", night(21, 0, 10)},
		{"a phone a year behind", 1, night(20, 23, 0).AddDate(-1, 0, 0), night(20, 23, 0), "23:01:00", night(20, 23, 1)},
		{"no team, back over midnight", 99, night(21, 0, 2), night(21, 0, 2), "23:58:00", night(20, 23, 58)},
		{"no team, forward over midnight", 99, night(20, 23, 58), night(20, 23, 58), "00:10:00", night(21, 0, 10)},
		{"no team, a phone set to a wrong date", 99, night(12, 0, 5), night(21, 0, 5), "23:58:00", night(20, 23, 58)},
		{"round not started, back over midnight", 3, night(21, 0, 2), night(21, 0, 2), "23:58:00", night(20, 23, 58)},
		{"round not started, a phone set to a wrong date", 3, night(12, 0, 5), night(21, 0, 5), "23:58:00", night(20, 23, 58)},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, clock := storeOfTheNight(t, start)
			*clock = test.recorded
			recordIn(t, store, contest.FinishRecorded{FinishID: "f1", Number: test.number, TapTime: test.tapped, Judge: "j1"})
			*clock = night(21, 18, 0)
			decided := decide(t, store, "f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", TimeOfDay: test.typed})
			if !decided.Report.Time.Equal(test.want) {
				t.Errorf("%s is %s, want %s", test.typed, decided.Report.Time, test.want)
			}
			elapsed := test.want.Sub(start)
			if has := test.number == 1 && elapsed >= 0; decided.HasElapsed != has || has && decided.Elapsed != elapsed {
				t.Errorf("elapsed %v %s, want %v %s", decided.HasElapsed, decided.Elapsed, has, elapsed)
			}
		})
	}
}

func TestTheDayOfACorrectedTimeIsThatOfTheRoundOfTheCorrectedNumber(t *testing.T) {
	store, clock := storeOfTheNight(t, night(20, 22, 0))
	*clock = night(21, 15, 0)
	recordIn(t, store, contest.FinishRecorded{FinishID: "f1", Number: 99, TapTime: night(21, 15, 0), Judge: "j1"})
	numbered := decide(t, store, "f1", contest.Decision{Action: contest.CorrectNumber, Version: "f1", Number: 1})
	timed := decide(t, store, "f1", contest.Decision{Action: contest.CorrectTime, Version: numbered.Report.Version, TimeOfDay: "21:58"})
	if want := night(20, 21, 58); !timed.Report.Time.Equal(want) {
		t.Errorf("21:58 is %s, want %s", timed.Report.Time, want)
	}
}

func TestAFinishAddedByHandIsOnTheDayClosestToItsReference(t *testing.T) {
	for _, test := range []struct {
		name   string
		number int
		now    time.Time
		typed  string
		want   time.Time
	}{
		{"after midnight, a time before it", 1, night(21, 0, 30), "23:58:00", night(20, 23, 58)},
		{"the next morning", 1, night(21, 9, 0), "23:58:00", night(20, 23, 58)},
		{"the next evening", 1, night(21, 20, 0), "00:10:00", night(21, 0, 10)},
		{"no team, after midnight", 99, night(21, 0, 30), "23:58:00", night(20, 23, 58)},
		{"round not started, after midnight", 3, night(21, 0, 30), "23:58:00", night(20, 23, 58)},
	} {
		t.Run(test.name, func(t *testing.T) {
			store, clock := storeOfTheNight(t, night(20, 22, 0))
			*clock = test.now
			decided, err := store.AddFinish(test.number, test.typed, "")
			if err != nil {
				t.Fatal(err)
			}
			if !decided.Report.Time.Equal(test.want) {
				t.Errorf("%s is %s, want %s", test.typed, decided.Report.Time, test.want)
			}
		})
	}
}

func TestACorrectedStartIsOnTheDayClosestToTheCurrentStart(t *testing.T) {
	for typed, starts := range map[string][2]time.Time{
		"23:58:00": {night(21, 0, 2), night(20, 23, 58)},
		"00:02:00": {night(20, 23, 58), night(21, 0, 2)},
		"09:05":    {night(20, 9, 0), night(20, 9, 5)},
	} {
		store, clock := storeOfTheNight(t, starts[0])
		*clock = night(21, 18, 0)
		if err := store.CorrectStart("r1", typed, "misread"); err != nil {
			t.Fatal(err)
		}
		round := store.State().Rounds[0]
		if !round.Start().Equal(starts[1]) || round.StartNote != "misread" {
			t.Errorf("%s from %s is %s with note %q, want %s", typed, starts[0], round.Start(), round.StartNote, starts[1])
		}
	}
}

func TestATypedTimeStaysThatTimeWhenTheClocksChangeOvernight(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	laptopZone := time.Local
	time.Local = zurich
	t.Cleanup(func() { time.Local = laptopZone })
	for _, test := range []struct {
		name        string
		start, want time.Time
		typed       string
	}{
		{"spring, back", time.Date(2026, 3, 30, 0, 2, 0, 0, zurich), time.Date(2026, 3, 29, 23, 58, 0, 0, zurich), "23:58:00"},
		{"spring, back over the change", time.Date(2026, 3, 29, 4, 0, 0, 0, zurich), time.Date(2026, 3, 28, 23, 58, 0, 0, zurich), "23:58:00"},
		{"spring, forward over the change", time.Date(2026, 3, 28, 23, 58, 0, 0, zurich), time.Date(2026, 3, 29, 4, 0, 0, 0, zurich), "04:00:00"},
		{"autumn, back over the change", time.Date(2026, 10, 25, 4, 0, 0, 0, zurich), time.Date(2026, 10, 24, 23, 58, 0, 0, zurich), "23:58:00"},
		{"autumn, forward over the change", time.Date(2026, 10, 24, 23, 58, 0, 0, zurich), time.Date(2026, 10, 25, 4, 0, 0, 0, zurich), "04:00:00"},
	} {
		store, _ := storeOfTheNight(t, test.start)
		if err := store.CorrectStart("r1", test.typed, ""); err != nil {
			t.Fatal(err)
		}
		if got := store.State().Rounds[0].Start(); !got.Equal(test.want) {
			t.Errorf("%s: %s is %s, want %s", test.name, test.typed, got, test.want)
		}
	}
}
