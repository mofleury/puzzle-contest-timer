package contest

import (
	"slices"
	"time"
)

// Read-only views of the log for one finish or count: which events touch it, which decisions are in effect and what each
// correction changed.

const (
	DecisionDiscard  = "discard"
	DecisionNumber   = "number"
	DecisionTime     = "time"
	DecisionAccepted = "accepted"
)

// ReportEntry is one event about a report. Current is set on the decision in effect for its kind; a decision that is
// not current has no effect: a later decision of its kind replaced it, it accepts a version corrected since, or the
// judge cancelled the finish, which wins over every decision.
type ReportEntry struct {
	Event Event
	// Index is the event's position in the log.
	Index    int
	Decision string
	Current  bool
	// Before and After are a correction's only: the values of the version it names, and of the one it makes.
	Before, After Values
}

// Values are what corrections change in a finish, at one of its versions; zero where the log does not say.
type Values struct {
	Number int
	Time   time.Time
}

func (e ReportEntry) NoEffect() bool { return e.Decision != "" && !e.Current }

// ReportHistories lists, by report ID, the events about each report by laptop time, ties in log order, with the decisions
// that the rebuild puts in effect. An event about no report is in none.
func ReportHistories(events []Event) map[string][]ReportEntry {
	histories := map[string][]ReportEntry{}
	for i, e := range events {
		if facts := e.Payload.Facts(); facts.ReportID != "" {
			histories[facts.ReportID] = append(histories[facts.ReportID], ReportEntry{Event: e, Index: i, Decision: facts.Decision})
		}
	}
	for id, entries := range histories {
		slices.SortStableFunc(entries, func(a, b ReportEntry) int { return a.Event.At.Compare(b.Event.At) })
		markInEffect(id, entries)
		setValues(id, entries)
	}
	return histories
}

func markInEffect(reportID string, entries []ReportEntry) {
	ordered := make([]Event, len(entries))
	isCount, cancelled := false, false
	for i, entry := range entries {
		ordered[i] = entry.Event
		switch entry.Event.Payload.(type) {
		case FinishRecorded, FinishAdded:
			isCount = false
		case CountRecorded, CountAdded:
			isCount = true
		case FinishCancelled:
			cancelled = true
		}
	}
	if cancelled && !isCount {
		return
	}
	_, inEffect := decisionsInEffect(reportID, ordered)
	for _, i := range inEffect {
		entries[i].Current = true
	}
}

// setValues gives each correction its values along the chain of versions, whatever the laptop times.
func setValues(reportID string, entries []ReportEntry) {
	var recorded Values
	correctionMaking := map[string]int{}
	for i, entry := range entries {
		switch p := entry.Event.Payload.(type) {
		case FinishRecorded:
			recorded = Values{Number: p.Number, Time: p.FinishTime()}
		case FinishAdded:
			recorded = Values{Number: p.Number, Time: p.Time}
		}
		// Corrections logged before versions existed have no ID, so none of them can be the one a version names.
		if creates, _, ok := correctionLink(entry.Event.Payload); ok && creates != "" {
			correctionMaking[creates] = i
		}
	}
	valuesBefore := func(correction int) Values {
		var before Values
		_, version, _ := correctionLink(entries[correction].Event.Payload)
		// Each correction is followed once, so that a damaged log whose corrections loop still opens.
		followed := map[int]bool{correction: true}
		for version != reportID {
			i, known := correctionMaking[version]
			if !known || followed[i] {
				return before
			}
			followed[i] = true
			before = before.or(correctedValues(entries[i].Event.Payload))
			_, version, _ = correctionLink(entries[i].Event.Payload)
		}
		return before.or(recorded)
	}
	for i := range entries {
		if _, _, ok := correctionLink(entries[i].Event.Payload); ok {
			entries[i].Before = valuesBefore(i)
			entries[i].After = correctedValues(entries[i].Event.Payload).or(entries[i].Before)
		}
	}
}

// correctedValues are the values a correction sets, the others zero.
func correctedValues(p Payload) Values {
	switch p := p.(type) {
	case FinishNumberCorrected:
		return Values{Number: p.Number}
	case FinishTimeCorrected:
		return Values{Time: p.Time}
	}
	return Values{}
}

// or takes from other the values that v lacks.
func (v Values) or(other Values) Values {
	if v.Number == 0 {
		v.Number = other.Number
	}
	if v.Time.IsZero() {
		v.Time = other.Time
	}
	return v
}
