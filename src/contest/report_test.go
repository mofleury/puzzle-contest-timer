package contest_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func reportOf(t *testing.T, events run, id string) contest.Report {
	t.Helper()
	report, ok := events.state().Report(id)
	if !ok {
		t.Fatalf("no report %s", id)
	}
	return report
}

func TestAReportIsGivenAsItNowStands(t *testing.T) {
	adjusted := fin("f1", 1, 5500)
	adjusted.AdjustedTime = at(5490)
	tapped := adjusted.TapTime
	finish := contest.Report{
		ID: "f1", Kind: contest.ReportFinish, Judge: "j1", Version: "f1", Number: 1, RecordedNumber: 1,
		Time: at(5490), TapTime: tapped, TimeChanged: true, RecordedAt: at(100),
	}
	counted := contest.Report{
		ID: "k1", Kind: contest.ReportCount, Judge: "j1", Version: "k1", Number: 2, RecordedNumber: 2,
		Time: at(1000), RecordedAt: at(101), Pieces: 120, Mode: contest.CountRemaining,
	}
	recorded := withTeams(0, adjusted, count("k1", 2, 120, contest.CountRemaining, 1000))
	with := func(r contest.Report, change func(*contest.Report)) contest.Report {
		change(&r)
		return r
	}
	for _, c := range []struct {
		name   string
		events []contest.Event
		want   contest.Report
	}{
		{"finish as recorded", nil, finish},
		{"count as recorded", nil, counted},
		{"number corrected", []contest.Event{ev(6000, renumber("n1", "f1", 2))},
			with(finish, func(r *contest.Report) { r.Version, r.Number = "n1", 2 })},
		{"time corrected", []contest.Event{ev(6000, retime("t1", "f1", 5000))},
			with(finish, func(r *contest.Report) { r.Version, r.Time = "t1", at(5000) })},
		{"number then time corrected, the number again", []contest.Event{ev(6000, renumber("n1", "f1", 2)), ev(6100, retime("t1", "n1", 5000)), ev(6200, renumber("n2", "t1", 3))},
			with(finish, func(r *contest.Report) { r.Version, r.Number, r.Time = "n2", 3, at(5000) })},
		{"finish discarded", []contest.Event{ev(6000, contest.FinishDiscarded{FinishID: "f1"})},
			with(finish, func(r *contest.Report) { r.Discarded = true })},
		{"finish restored", []contest.Event{ev(6000, contest.FinishDiscarded{FinishID: "f1"}), ev(6100, contest.FinishRestored{FinishID: "f1"})}, finish},
		{"finish cancelled", []contest.Event{ev(6000, contest.FinishCancelled{ID: "x1", FinishID: "f1", Judge: "j1"})},
			with(finish, func(r *contest.Report) { r.Cancelled = true })},
		{"finish accepted", []contest.Event{ev(6000, accept("f1", "f1"))},
			with(finish, func(r *contest.Report) { r.Accepted = true })},
		{"finish accepted then corrected", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, retime("t1", "f1", 5480))},
			with(finish, func(r *contest.Report) { r.Version, r.Time = "t1", at(5480) })},
		{"count discarded", []contest.Event{ev(6000, contest.CountDiscarded{CountID: "k1"})},
			with(counted, func(r *contest.Report) { r.Discarded = true })},
		{"count accepted", []contest.Event{ev(6000, accept("k1", "k1"))},
			with(counted, func(r *contest.Report) { r.Accepted = true })},
		{"a cancel that names a count", []contest.Event{ev(6000, contest.FinishCancelled{ID: "x1", FinishID: "k1", Judge: "j1"})}, counted},
		{"finish added by hand", []contest.Event{ev(6000, contest.FinishAdded{FinishID: "o1", Number: 2, Time: at(404)})},
			contest.Report{
				ID: "o1", Kind: contest.ReportFinish, Judge: contest.Organizer, Version: "o1", Number: 2, RecordedNumber: 2,
				Time: at(404), TapTime: at(404), RecordedAt: at(6000),
			}},
		{"count added by hand", []contest.Event{ev(6000, contest.CountAdded{ID: "o1", Number: 2, Pieces: 30, Mode: contest.CountPlaced})},
			contest.Report{
				ID: "o1", Kind: contest.ReportCount, Judge: contest.Organizer, Version: "o1", Number: 2, RecordedNumber: 2,
				Time: at(6000), RecordedAt: at(6000), Pieces: 30, Mode: contest.CountPlaced,
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			events := recorded.then(c.events...)
			if got := reportOf(t, events, c.want.ID); got != c.want {
				t.Errorf("report\n got %+v\nwant %+v", got, c.want)
			}
			state := events.state()
			live := slices.Contains(slices.Concat(contest.LiveFinishes(state), contest.LiveCounts(state)), c.want)
			if live == (c.want.Discarded || c.want.Cancelled) {
				t.Errorf("among those that count: %v", live)
			}
			if !slices.Contains(state.Reports(), c.want) {
				t.Errorf("not in the list of all reports: %+v", state.Reports())
			}
		})
	}
	if report, ok := recorded.state().Report("nope"); ok {
		t.Errorf("an unknown ID gives %+v", report)
	}
}

func TestAFinishNeitherAdjustedNorCorrectedHasItsTapTimeUnchanged(t *testing.T) {
	tapped := fin("f1", 1, 204)
	if f := reportOf(t, withTeams(0, tapped), "f1"); f.TimeChanged || !f.Time.Equal(tapped.TapTime) {
		t.Errorf("as tapped: %+v", f)
	}
	corrected := withTeams(0, tapped).then(ev(6000, retime("t1", "f1", 304)))
	if f := reportOf(t, corrected, "f1"); !f.TimeChanged || !f.TapTime.Equal(tapped.TapTime) {
		t.Errorf("corrected: %+v", f)
	}
}

func TestALogWrittenBeforeReportsHadTheirNameStillOpens(t *testing.T) {
	var lines []json.RawMessage
	for _, line := range []string{
		`{"at":"2026-12-20T09:00:04Z","kind":"round_started","data":{"round_id":"r1"}}`,
		`{"at":"2026-12-20T10:40:00Z","kind":"finish_recorded","data":{"finish_id":"f1","number":1,"tap_time":"2026-12-20T10:39:00Z","clock_gap_ms":0,"judge":"j1"}}`,
		`{"at":"2026-12-20T10:41:00Z","kind":"finish_recorded","data":{"finish_id":"f2","number":2,"tap_time":"2026-12-20T10:40:00Z","clock_gap_ms":0,"judge":"j1"}}`,
		`{"at":"2026-12-20T10:42:00Z","kind":"item_accepted","data":{"item_id":"f1","version":"f1","note":"seen"}}`,
		`{"at":"2026-12-20T10:43:00Z","kind":"item_accepted","data":{"item_id":"f2","version":"f2"}}`,
		`{"at":"2026-12-20T10:44:00Z","kind":"item_acceptance_withdrawn","data":{"item_id":"f2","version":"f2"}}`,
	} {
		lines = append(lines, json.RawMessage(line))
	}
	setup, err := contest.EncodeSetup(testSetup())
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(failingLog{}, lines, failingSaver{}, setup, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	for id, accepted := range map[string]bool{"f1": true, "f2": false} {
		if report, ok := store.State().Report(id); !ok || report.Accepted != accepted {
			t.Errorf("%s: %+v, want accepted %v", id, report, accepted)
		}
	}
	for i, event := range store.Events() {
		if line, err := contest.Encode(event); err != nil || string(line) != string(lines[i]) {
			t.Errorf("written again as %s, %v, want %s", line, err, lines[i])
		}
	}
}
