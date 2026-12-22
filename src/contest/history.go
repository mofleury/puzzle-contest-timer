package contest

import "slices"

// Read-only views of the log for one finish or count: which events touch it and which decisions are in effect.

const (
	DecisionDiscard  = "discard"
	DecisionNumber   = "number"
	DecisionTime     = "time"
	DecisionAccepted = "accepted"
)

// ReportOf is the finish or count an event is about: the judge's message that creates it, its cancel, or a decision.
func ReportOf(p Payload) (string, bool) {
	switch p := p.(type) {
	case FinishRecorded:
		return p.FinishID, true
	case FinishAdded:
		return p.FinishID, true
	case FinishCancelled:
		return p.FinishID, true
	case CountRecorded:
		return p.ID, true
	case CountAdded:
		return p.ID, true
	case FinishDiscarded:
		return p.FinishID, true
	case FinishRestored:
		return p.FinishID, true
	case CountDiscarded:
		return p.CountID, true
	case CountRestored:
		return p.CountID, true
	case FinishNumberCorrected:
		return p.FinishID, true
	case FinishTimeCorrected:
		return p.FinishID, true
	case ReportAccepted:
		return p.ReportID, true
	case ReportAcceptanceWithdrawn:
		return p.ReportID, true
	}
	return "", false
}

// DecisionKind is the kind of decision an event makes, or "" for any other event.
func DecisionKind(p Payload) string {
	switch p.(type) {
	case FinishDiscarded, FinishRestored, CountDiscarded, CountRestored:
		return DecisionDiscard
	case FinishNumberCorrected:
		return DecisionNumber
	case FinishTimeCorrected:
		return DecisionTime
	case ReportAccepted, ReportAcceptanceWithdrawn:
		return DecisionAccepted
	}
	return ""
}

// ReportEntry is one event about a report. Current is set on the decision in effect for its kind; a decision that is
// not current has no effect: a later decision of its kind replaced it, it accepts a version corrected since, or the
// judge cancelled the finish, which wins over every decision.
type ReportEntry struct {
	Event    Event
	Decision string
	Current  bool
}

func (e ReportEntry) NoEffect() bool { return e.Decision != "" && !e.Current }

// ReportHistory lists the events about one report by laptop time, ties in log order, with the decisions that the rebuild
// puts in effect.
func ReportHistory(events []Event, reportID string) []ReportEntry {
	var entries []ReportEntry
	cancelled := false
	for _, e := range events {
		if id, ok := ReportOf(e.Payload); ok && id == reportID {
			entries = append(entries, ReportEntry{Event: e, Decision: DecisionKind(e.Payload)})
			_, isCancel := e.Payload.(FinishCancelled)
			cancelled = cancelled || isCancel
		}
	}
	slices.SortStableFunc(entries, func(a, b ReportEntry) int { return a.Event.At.Compare(b.Event.At) })
	if cancelled {
		return entries
	}
	ordered := make([]Event, len(entries))
	for i, entry := range entries {
		ordered[i] = entry.Event
	}
	_, inEffect := decisionsInEffect(reportID, ordered)
	for _, i := range inEffect {
		entries[i].Current = true
	}
	return entries
}
