package contest

import (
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
	got := ReportHistory(events, "f1")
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

	cancelled := ReportHistory(append(events, event(5, FinishCancelled{ID: "x", FinishID: "f1"})), "f1")
	for _, entry := range cancelled {
		if entry.Current {
			t.Errorf("a decision is in effect after a cancel: %+v", entry)
		}
	}
}
