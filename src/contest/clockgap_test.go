package contest_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func gap(ms, errorMS int) contest.ClockGap { return contest.ClockGap{MS: ms, ErrorMS: errorMS} }

// corrected is a finish as a phone sends it: its tap time on the laptop's clock, the gap applied and the next one.
func corrected(f contest.FinishRecorded, applied, next contest.ClockGap) contest.FinishRecorded {
	f.PhoneTapTime = f.TapTime.Add(applied.Duration())
	f.ClockGapMS, f.ClockGapErrorMS, f.NextClockGap = applied.MS, applied.ErrorMS, next
	return f
}

// moved is a finish whose phone's clock jumped 9 s ahead between the two measures.
func moved(f contest.FinishRecorded) contest.FinishRecorded {
	return corrected(f, gap(-3000, 40), gap(6000, 40))
}

func TestAFinishIsUncertainWhenTheClockMovedBetweenTheTwoMeasures(t *testing.T) {
	oldKind := fin("f1", 1, 204)
	oldKind.ClockGapMS = 45_000
	oldKindWithNext := oldKind
	oldKindWithNext.ClockGapErrorMS, oldKindWithNext.NextClockGap = 40, gap(0, 40)
	adjusted := moved(fin("f1", 1, 204))
	adjusted.AdjustedTime = at(200)
	for _, c := range []struct {
		name      string
		finish    contest.FinishRecorded
		uncertain bool
	}{
		{"clock far off but steady", corrected(fin("f1", 1, 204), gap(-600_000, 40), gap(-600_010, 40)), false},
		{"moved by 1 s and the errors", corrected(fin("f1", 1, 204), gap(-3000, 40), gap(-1900, 60)), false},
		{"moved ahead by more", corrected(fin("f1", 1, 204), gap(-3000, 40), gap(-1899, 60)), true},
		{"moved back by more", corrected(fin("f1", 1, 204), gap(-3000, 40), gap(-4101, 60)), true},
		{"a slow next reply that could explain it", corrected(fin("f1", 1, 204), gap(0, 40), gap(2500, 2500)), false},
		{"a slow next reply that could not", corrected(fin("f1", 1, 204), gap(0, 40), gap(9000, 2500)), true},
		{"a slow measure applied", corrected(fin("f1", 1, 204), gap(2500, 2500), gap(0, 40)), false},
		{"time adjusted by the judge", adjusted, true},
		{"no next measure", corrected(fin("f1", 1, 204), gap(-3000, 40), contest.ClockGap{}), false},
		{"recorded before gaps were corrected", oldKind, false},
		{"not corrected, whatever else it says", oldKindWithNext, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			events := withTeams(0, c.finish)
			want := map[string]string{}
			if c.uncertain {
				want["f1"] = contest.FlagUncertain
			}
			assertCodes(t, events, want)
			if r := row(t, events, 1); r.FinishID != "f1" || r.Rank != 1 || r.Elapsed != c.finish.FinishTime().Sub(at(4)).Truncate(time.Second) {
				t.Errorf("the finish does not count with its time: %+v", r)
			}
		})
	}
}

func TestAnotherFlagComesBeforeTheUncertainTime(t *testing.T) {
	uncertain := contest.FlagUncertain
	for _, c := range []struct {
		name   string
		events run
		want   map[string]string
	}{
		{"unknown number", withTeams(0, moved(fin("f1", 99, 204))), map[string]string{"f1": contest.FlagUnknown}},
		{"unknown number corrected", withTeams(0, moved(fin("f1", 99, 204))).then(ev(6000, renumber("n1", "f1", 1))), map[string]string{"f1": uncertain}},
		{"before the start", withTeams(0, moved(fin("f1", 1, 1))), map[string]string{"f1": contest.FlagBeforeStart}},
		{"past the time limit", withTeams(0, moved(fin("f1", 1, 5500))), map[string]string{"f1": contest.FlagLate}},
		{"a late finish accepted is accepted whole", withTeams(0, moved(fin("f1", 1, 5500))).then(ev(6000, accept("f1", "f1"))), nil},
		{"both finishes of a team", withTeams(0, moved(fin("f1", 1, 204)), moved(fin("f2", 1, 304))), map[string]string{"f1": uncertain, "f2": contest.FlagDup}},
		{"the earlier one discarded", withTeams(0, moved(fin("f1", 1, 204)), moved(fin("f2", 1, 304))).then(ev(6000, contest.FinishDiscarded{FinishID: "f1"})), map[string]string{"f2": uncertain}},
		{"cancelled by its judge", withTeams(0, moved(fin("f1", 1, 204)), contest.FinishCancelled{ID: "x", FinishID: "f1", Judge: "j1"}), nil},
	} {
		t.Run(c.name, func(t *testing.T) { assertCodes(t, c.events, c.want) })
	}
}

func TestEachDecisionOnAnUncertainTimeClearsItsFlagAndItsUndoRaisesItAgain(t *testing.T) {
	for _, decision := range []contest.Decision{
		{Action: contest.Accept, Version: "f1"},
		{Action: contest.CorrectTime, Version: "f1", TimeOfDay: at(195).Local().Format(time.TimeOnly)},
		{Action: contest.Discard},
	} {
		t.Run(string(decision.Action), func(t *testing.T) {
			store := decisionStore(t, moved(fin("f1", 1, 204)))
			assertUncertain := func(when string, want bool) {
				t.Helper()
				if got := flagCodes(store)["f1"] == contest.FlagUncertain; got != want {
					t.Errorf("%s: uncertain %v, want %v (flags %v)", when, got, want, flagCodes(store))
				}
			}
			before := storedReport(t, store, "f1")
			assertUncertain("before", true)
			decided := decide(t, store, "f1", decision)
			assertUncertain("decided", false)
			if decision.Action == contest.CorrectTime && !decided.Report.Time.Equal(at(195)) {
				t.Errorf("corrected to %s", decided.Report.Time)
			}
			undone := decide(t, store, "f1", *decided.Undo).Report
			assertUncertain("undone", true)
			if !undone.Time.Equal(before.Time) || undone.Discarded || undone.Accepted {
				t.Errorf("undone as %+v, was %+v", undone, before)
			}
		})
	}
	t.Run("a correction undone back to another correction stays certain", func(t *testing.T) {
		store := decisionStore(t, moved(fin("f1", 1, 204)))
		first := decide(t, store, "f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", Time: at(195)})
		second := decide(t, store, "f1", contest.Decision{Action: contest.CorrectTime, Version: first.Report.Version, Time: at(190)})
		decide(t, store, "f1", *second.Undo)
		if flags := flagCodes(store); len(flags) != 0 {
			t.Errorf("flags %v", flags)
		}
	})
}

func TestTheLatestGapIsTheMorePreciseUnlessTheClockMoved(t *testing.T) {
	for _, c := range []struct{ applied, next, want contest.ClockGap }{
		{gap(-3000, 40), gap(-2990, 30), gap(-2990, 30)},
		{gap(-3000, 40), gap(-1500, 2000), gap(-3000, 40)},
		{gap(-3000, 40), gap(6000, 2000), gap(6000, 2000)},
		{gap(-3000, 40), contest.ClockGap{}, gap(-3000, 40)},
	} {
		if got := c.applied.Latest(c.next); got != c.want {
			t.Errorf("%+v then %+v: %+v, want %+v", c.applied, c.next, got, c.want)
		}
	}
}

func TestALogOfBothKindsOfFinishesKeepsEachOnesTimes(t *testing.T) {
	lines := []json.RawMessage{
		json.RawMessage(`{"at":"2026-12-20T09:00:04Z","kind":"round_started","data":{"round_id":"r1"}}`),
		json.RawMessage(`{"at":"2026-12-20T09:20:00Z","kind":"finish_recorded","data":{"finish_id":"old","number":1,"tap_time":"2026-12-20T09:19:00Z","adjusted_time":"2026-12-20T09:18:50Z","clock_gap_ms":-30000,"judge":"j1"}}`),
		json.RawMessage(`{"at":"2026-12-20T09:30:00Z","kind":"finish_recorded","data":{"finish_id":"new","number":2,"tap_time":"2026-12-20T09:29:33Z","clock_gap_ms":-3000,"judge":"j1","phone_tap_time":"2026-12-20T09:29:30Z","clock_gap_error_ms":41,"next_clock_gap":{"ms":6000,"error_ms":38}}}`),
	}
	setup, err := contest.EncodeSetup(testSetup())
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(failingLog{}, lines, failingSaver{}, setup, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	clock := func(text string) time.Time {
		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}
	if got, want := storedReport(t, store, "old"), (contest.Report{
		ID: "old", Kind: contest.ReportFinish, Judge: "j1", Version: "old", Number: 1, RecordedNumber: 1,
		Time: clock("2026-12-20T09:18:50Z"), TapTime: clock("2026-12-20T09:19:00Z"), TimeChanged: true,
		RecordedAt: clock("2026-12-20T09:20:00Z"), ClockGap: gap(-30000, 0),
	}); got != want {
		t.Errorf("old finish\n got %+v\nwant %+v", got, want)
	}
	if got := storedReport(t, store, "new"); !got.Time.Equal(clock("2026-12-20T09:29:33Z")) || !got.PhoneTapTime.Equal(clock("2026-12-20T09:29:30Z")) {
		t.Errorf("new finish %+v", got)
	}
	if flags := flagCodes(store); len(flags) != 1 || flags["new"] != contest.FlagUncertain {
		t.Errorf("flags %v", flags)
	}
	for i, event := range store.Events() {
		if line, err := contest.Encode(event); err != nil || !slices.Equal(line, lines[i]) {
			t.Errorf("written again as %s, %v, want %s", line, err, lines[i])
		}
	}
}
