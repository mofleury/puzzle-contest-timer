package contest

import (
	"maps"
	"testing"
	"time"
)

func TestReportHistoryMarksTheDecisionInEffectPerKindAndNothingAfterACancel(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	event := func(minutes int, p Payload) Event {
		return Event{At: at.Add(time.Duration(minutes) * time.Minute), Payload: p}
	}
	events := []Event{
		event(3, FinishNumberCorrected{ID: "n2", FinishID: "f1", Corrects: "n1", Number: 5}),
		event(1, FinishRecorded{FinishID: "f1", Number: 4}),
		event(2, FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 3}),
		event(4, FinishDiscarded{FinishID: "f1"}),
		event(1, FinishRecorded{FinishID: "other", Number: 4}),
	}
	got := ReportHistories(events)["f1"]
	wantCurrent := []bool{false, false, true, true}
	if len(got) != len(wantCurrent) {
		t.Fatalf("entries %+v", got)
	}
	for i, want := range wantCurrent {
		if got[i].Current != want {
			t.Errorf("entry %d current = %v, want %v", i, got[i].Current, want)
		}
	}
	if !got[1].NoEffect() || got[0].NoEffect() {
		t.Errorf("no effect: %+v", got)
	}

	cancelled := ReportHistories(append(events, event(5, FinishCancelled{ID: "x", FinishID: "f1"})))["f1"]
	for _, entry := range cancelled {
		if entry.Current {
			t.Errorf("a decision is in effect after a cancel: %+v", entry)
		}
	}
}

func TestACancelThatNamesACountLeavesItsDecisionsInEffect(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	for _, recorded := range []Payload{CountRecorded{ID: "k1", Number: 2, Mode: CountPlaced, CountedAt: at}, CountAdded{ID: "k1", Number: 2, Mode: CountPlaced}} {
		events := []Event{
			{At: at, Payload: recorded},
			{At: at.Add(time.Minute), Payload: CountDiscarded{CountID: "k1"}},
			{At: at.Add(2 * time.Minute), Payload: FinishCancelled{ID: "x", FinishID: "k1"}},
		}
		report, _ := Build(Setup{}, events).Report("k1")
		if entry := ReportHistories(events)["k1"][1]; !report.Discarded || !entry.Current || entry.NoEffect() {
			t.Errorf("%s: discarded %v, in the history %+v", recorded.Kind(), report.Discarded, entry)
		}
	}
}

func TestACorrectionsValuesComeFromTheVersionItNames(t *testing.T) {
	tapped := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	minute := func(m int) time.Time { return tapped.Add(time.Duration(m) * time.Minute) }
	number := func(id, corrects string, n int) Payload {
		return FinishNumberCorrected{ID: id, FinishID: "f1", Corrects: corrects, Number: n}
	}
	timed := func(id, corrects string, m int) Payload {
		return FinishTimeCorrected{ID: id, FinishID: "f1", Corrects: corrects, Time: minute(m)}
	}
	tap := FinishRecorded{FinishID: "f1", Number: 101, TapTime: tapped}
	adjusted := FinishRecorded{FinishID: "f1", Number: 101, TapTime: tapped, AdjustedTime: minute(-1)}
	added := FinishAdded{FinishID: "f1", Number: 101, Time: minute(5)}
	type change struct{ before, after Values }
	for _, c := range []struct {
		name string
		// payloads are logged in this order, each one minute before the previous by laptop time.
		payloads []Payload
		want     map[string]change
	}{
		{"numbers", []Payload{tap, number("n1", "f1", 102), number("n2", "n1", 103)}, map[string]change{
			"n1": {Values{101, tapped}, Values{102, tapped}},
			"n2": {Values{102, tapped}, Values{103, tapped}},
		}},
		{"number and time share the chain", []Payload{adjusted, number("n1", "f1", 102), timed("t1", "n1", 3), number("n2", "t1", 103), timed("t2", "n2", 4)}, map[string]change{
			"n1": {Values{101, minute(-1)}, Values{102, minute(-1)}},
			"t1": {Values{102, minute(-1)}, Values{102, minute(3)}},
			"n2": {Values{102, minute(3)}, Values{103, minute(3)}},
			"t2": {Values{103, minute(3)}, Values{103, minute(4)}},
		}},
		{"added by hand, logged in the reverse order", []Payload{number("n2", "n1", 103), number("n1", "f1", 102), added}, map[string]change{
			"n1": {Values{101, minute(5)}, Values{102, minute(5)}},
			"n2": {Values{102, minute(5)}, Values{103, minute(5)}},
		}},
		{"two corrections of the same version", []Payload{tap, number("n1", "f1", 102), number("n2", "f1", 103)}, map[string]change{
			"n1": {Values{101, tapped}, Values{102, tapped}},
			"n2": {Values{101, tapped}, Values{103, tapped}},
		}},
		{"a version missing", []Payload{tap, number("n2", "gone", 103), timed("t1", "n2", 3)}, map[string]change{
			"n2": {Values{}, Values{Number: 103}},
			"t1": {Values{Number: 103}, Values{103, minute(3)}},
		}},
		{"corrections without a version", []Payload{tap, number("", "", 102), number("", "", 103)}, map[string]change{
			"": {Values{}, Values{Number: 103}},
		}},
		{"a loop", []Payload{tap, number("n1", "n2", 102), number("n2", "n1", 103), timed("t1", "t1", 3)}, map[string]change{
			"n1": {Values{Number: 103}, Values{Number: 102}},
			"n2": {Values{Number: 102}, Values{Number: 103}},
			"t1": {Values{}, Values{Time: minute(3)}},
		}},
		{"the finish missing", []Payload{number("n1", "f1", 102)}, map[string]change{
			"n1": {Values{}, Values{Number: 102}},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var events []Event
			for i, p := range c.payloads {
				events = append(events, Event{At: minute(60 - i), Payload: p})
			}
			Build(Setup{}, events)
			got := map[string]change{}
			for _, entry := range ReportHistories(events)["f1"] {
				if events[entry.Index] != entry.Event {
					t.Errorf("%+v is not at %d in the log", entry.Event, entry.Index)
				}
				if id, _, ok := correctionLink(entry.Event.Payload); !ok {
					if entry.Before != (Values{}) || entry.After != (Values{}) {
						t.Errorf("not a correction: %+v", entry)
					}
				} else if _, seen := got[id]; !seen {
					got[id] = change{entry.Before, entry.After}
				}
			}
			if !maps.Equal(got, c.want) {
				t.Errorf("got %+v\nwant %+v", got, c.want)
			}
		})
	}
}
