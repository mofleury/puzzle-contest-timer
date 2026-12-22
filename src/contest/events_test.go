package contest

import (
	"maps"
	"slices"
	"testing"
	"time"
)

func TestEveryKindOfEventSurvivesTheLogAndStatesItsFacts(t *testing.T) {
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	untested := maps.Clone(payloadKinds)
	for _, c := range []struct {
		payload Payload
		want    Facts
	}{
		{ScreenKeyCreated{Key: "key"}, Facts{}},
		{RoundStarted{RoundID: "r1"}, Facts{RoundID: "r1", Author: Organizer}},
		{RoundStartCorrected{RoundID: "r1", StartedAt: at, Note: "n"}, Facts{RoundID: "r1", Author: Organizer, Note: "n"}},
		{FinishRecorded{FinishID: "f1", Number: 1, TapTime: at, ClockGapMS: 20, Judge: "j1"}, Facts{ReportID: "f1", Author: "j1"}},
		{FinishRecorded{FinishID: "f1", Number: 1, TapTime: at, AdjustedTime: at.Add(-time.Minute), Judge: "j1"}, Facts{ReportID: "f1", Author: "j1"}},
		{FinishRecorded{FinishID: "f1", Number: 1, TapTime: at, ClockGapMS: -3000, PhoneTapTime: at.Add(-3 * time.Second), ClockGapErrorMS: 20, NextClockGap: ClockGap{MS: 0, ErrorMS: 30}, Judge: "j1"}, Facts{ReportID: "f1", Author: "j1"}},
		{FinishCancelled{ID: "x1", FinishID: "f1", Judge: "j1"}, Facts{ReportID: "f1", Author: "j1"}},
		{CountRecorded{ID: "k1", Number: 2, Pieces: 40, Mode: CountPlaced, Judge: "j1", CountedAt: at}, Facts{ReportID: "k1", Author: "j1"}},
		{FinishDiscarded{FinishID: "f1", Note: "n"}, Facts{ReportID: "f1", Author: Organizer, Note: "n", Decision: DecisionDiscard}},
		{FinishRestored{FinishID: "f1", Note: "n"}, Facts{ReportID: "f1", Author: Organizer, Note: "n", Decision: DecisionDiscard}},
		{CountDiscarded{CountID: "k1", Note: "n"}, Facts{ReportID: "k1", Author: Organizer, Note: "n", Decision: DecisionDiscard}},
		{CountRestored{CountID: "k1", Note: "n"}, Facts{ReportID: "k1", Author: Organizer, Note: "n", Decision: DecisionDiscard}},
		{FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 7, Note: "n"}, Facts{ReportID: "f1", Author: Organizer, Note: "n", Decision: DecisionNumber}},
		{FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "n1", Time: at, Note: "n"}, Facts{ReportID: "f1", Author: Organizer, Note: "n", Decision: DecisionTime}},
		{ReportAccepted{ReportID: "k1", Version: "k1", Note: "n"}, Facts{ReportID: "k1", Author: Organizer, Note: "n", Decision: DecisionAccepted}},
		{ReportAcceptanceWithdrawn{ReportID: "k1", Version: "k1", Note: "n"}, Facts{ReportID: "k1", Author: Organizer, Note: "n", Decision: DecisionAccepted}},
		{FinishAdded{FinishID: "o1", Number: 3, Time: at, Note: "n"}, Facts{ReportID: "o1", Author: Organizer, Note: "n"}},
		{CountAdded{ID: "o2", Number: 3, Pieces: 20, Mode: CountRemaining, Note: "n"}, Facts{ReportID: "o2", Author: Organizer, Note: "n"}},
		{JudgePinSet{Pin: "123456"}, Facts{Author: Organizer}},
		{JudgeSignedIn{JudgeID: "j1", Name: "Jade", TokenHash: "h", Route: RouteLocal}, Facts{Author: "j1"}},
		{JudgeSignedOut{JudgeID: "j1"}, Facts{Author: "j1"}},
	} {
		kind := c.payload.Kind()
		delete(untested, kind)
		if got := c.payload.Facts(); got != c.want {
			t.Errorf("%s: facts %+v, want %+v", kind, got, c.want)
		}
		event := Event{At: at, Payload: c.payload}
		line, err := Encode(event)
		if err != nil {
			t.Errorf("%s: %v", kind, err)
			continue
		}
		if got, err := Decode(line); err != nil || got != event {
			t.Errorf("%s: read back as %+v, %v, want %+v", line, got, err, event)
		}
	}
	if len(untested) > 0 {
		t.Errorf("kinds not in this test: %v", slices.Sorted(maps.Keys(untested)))
	}
}
