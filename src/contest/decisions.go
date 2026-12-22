package contest

import "time"

// Organizer decisions act on one finish or count by its ID and are only stored by their apply; which ones are in effect
// is worked out once all are known, and flags and rankings read that. A report's version is the ID of its last correction,
// else its own ID. Each correction names the version it corrects, so a report's corrections form one chain and the last
// one gives the version, whatever the laptop's clock said. An acceptance or its withdrawal names the version it is about
// and has no effect on any other.

// Organizer is the judge of the finishes and counts the organizer adds by hand.
const Organizer = "organizer"

func (s *State) storeDecision(at time.Time, p Payload) {
	reportID := p.Facts().ReportID
	if s.decisionEvents == nil {
		s.decisionEvents = map[string][]Event{}
	}
	s.decisionEvents[reportID] = append(s.decisionEvents[reportID], Event{At: at, Payload: p})
}

// settleReports brings the stored reports to how they stand once every cancel and decision is known. A cancel is about a
// finish: one that names a count has no effect.
func (s *State) settleReports() {
	for id, r := range s.reports {
		_, cancelled := s.Cancels[id]
		r.Cancelled = cancelled && r.Kind == ReportFinish
		events := s.decisionEvents[id]
		version, inEffect := decisionsInEffect(id, events)
		r.Version = version
		for _, i := range inEffect {
			switch p := events[i].Payload.(type) {
			case FinishDiscarded, CountDiscarded:
				r.Discarded = true
			case ReportAccepted:
				r.Accepted = true
			case FinishNumberCorrected:
				r.Number = p.Number
			case FinishTimeCorrected:
				r.UncertainTime = r.UncertainTime && p.Time.Equal(r.Time)
				r.Time, r.TimeChanged = p.Time, true
			}
		}
		s.reports[id] = r
	}
}

// decisionsInEffect reads a report's events, given by laptop time, and gives the report's version and the position of the
// event in effect for each kind of decision. Discards and restores, and the acceptances and withdrawals of the current
// version, are settled by the latest.
func decisionsInEffect(reportID string, events []Event) (version string, inEffect map[string]int) {
	correctionOf := map[string]int{}
	for i, e := range events {
		if _, corrects, ok := correctionLink(e.Payload); ok {
			correctionOf[corrects] = i
		}
	}
	version, inEffect = reportID, map[string]int{}
	for {
		i, corrected := correctionOf[version]
		if !corrected {
			break
		}
		// Each link is followed once, so that a damaged log whose corrections loop still opens.
		delete(correctionOf, version)
		version, _, _ = correctionLink(events[i].Payload)
		inEffect[events[i].Payload.Facts().Decision] = i
	}
	for i, e := range events {
		switch decision := e.Payload.Facts().Decision; decision {
		case DecisionDiscard:
			inEffect[decision] = i
		case DecisionAccepted:
			if versionAccepted(e.Payload) == version {
				inEffect[decision] = i
			}
		}
	}
	return version, inEffect
}

// correctionLink gives the version a correction creates and the one it corrects.
func correctionLink(p Payload) (creates, corrects string, ok bool) {
	switch p := p.(type) {
	case FinishNumberCorrected:
		return p.ID, p.Corrects, true
	case FinishTimeCorrected:
		return p.ID, p.Corrects, true
	}
	return "", "", false
}

// versionAccepted is the version an acceptance or its withdrawal is about.
func versionAccepted(p Payload) string {
	switch p := p.(type) {
	case ReportAccepted:
		return p.Version
	case ReportAcceptanceWithdrawn:
		return p.Version
	}
	return ""
}

type FinishDiscarded struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishDiscarded) Kind() string { return "finish_discarded" }

func (p FinishDiscarded) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: Organizer, Note: p.Note, Decision: DecisionDiscard}
}

func (p FinishDiscarded) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

type FinishRestored struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishRestored) Kind() string { return "finish_restored" }

func (p FinishRestored) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: Organizer, Note: p.Note, Decision: DecisionDiscard}
}

func (p FinishRestored) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

type CountDiscarded struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountDiscarded) Kind() string { return "count_discarded" }

func (p CountDiscarded) Facts() Facts {
	return Facts{ReportID: p.CountID, Author: Organizer, Note: p.Note, Decision: DecisionDiscard}
}

func (p CountDiscarded) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

type CountRestored struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountRestored) Kind() string { return "count_restored" }

func (p CountRestored) Facts() Facts {
	return Facts{ReportID: p.CountID, Author: Organizer, Note: p.Note, Decision: DecisionDiscard}
}

func (p CountRestored) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

// FinishNumberCorrected creates the version ID of the finish from the version it corrects.
type FinishNumberCorrected struct {
	ID       string `json:"id"`
	FinishID string `json:"finish_id"`
	Corrects string `json:"corrects"`
	Number   int    `json:"number"`
	Note     string `json:"note,omitempty"`
}

func (FinishNumberCorrected) Kind() string { return "finish_number_corrected" }

func (p FinishNumberCorrected) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: Organizer, Note: p.Note, Decision: DecisionNumber}
}

func (p FinishNumberCorrected) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

// FinishTimeCorrected creates the version ID of the finish from the version it corrects.
type FinishTimeCorrected struct {
	ID       string    `json:"id"`
	FinishID string    `json:"finish_id"`
	Corrects string    `json:"corrects"`
	Time     time.Time `json:"time"`
	Note     string    `json:"note,omitempty"`
}

func (FinishTimeCorrected) Kind() string { return "finish_time_corrected" }

func (p FinishTimeCorrected) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: Organizer, Note: p.Note, Decision: DecisionTime}
}

func (p FinishTimeCorrected) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

// ReportAccepted accepts one version of a finish, late or of uncertain time, or of an early count.
type ReportAccepted struct {
	ReportID string `json:"item_id"`
	Version  string `json:"version"`
	Note     string `json:"note,omitempty"`
}

func (ReportAccepted) Kind() string { return "item_accepted" }

func (p ReportAccepted) Facts() Facts {
	return Facts{ReportID: p.ReportID, Author: Organizer, Note: p.Note, Decision: DecisionAccepted}
}

func (p ReportAccepted) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

// ReportAcceptanceWithdrawn takes back the acceptance of one version of a finish or count: it is flagged again.
type ReportAcceptanceWithdrawn struct {
	ReportID string `json:"item_id"`
	Version  string `json:"version"`
	Note     string `json:"note,omitempty"`
}

func (ReportAcceptanceWithdrawn) Kind() string { return "item_acceptance_withdrawn" }

func (p ReportAcceptanceWithdrawn) Facts() Facts {
	return Facts{ReportID: p.ReportID, Author: Organizer, Note: p.Note, Decision: DecisionAccepted}
}

func (p ReportAcceptanceWithdrawn) apply(state *State, at time.Time) {
	state.storeDecision(at, p)
}

// FinishAdded is a finish the organizer records by hand; its finish ID is made by the caller.
type FinishAdded struct {
	FinishID string    `json:"finish_id"`
	Number   int       `json:"number"`
	Time     time.Time `json:"time"`
	Note     string    `json:"note,omitempty"`
}

func (FinishAdded) Kind() string { return "finish_added" }

func (p FinishAdded) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: Organizer, Note: p.Note}
}

func (p FinishAdded) apply(state *State, at time.Time) {
	state.storeReport(Report{
		ID: p.FinishID, Kind: ReportFinish, Judge: Organizer, Number: p.Number, Time: p.Time, TapTime: p.Time, RecordedAt: at,
	})
}

// CountAdded is a count the organizer records by hand, counted at the event's laptop time; its ID is made by the caller.
type CountAdded struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Pieces int    `json:"pieces"`
	Mode   string `json:"mode"`
	Note   string `json:"note,omitempty"`
}

func (CountAdded) Kind() string { return "count_added" }

func (p CountAdded) Facts() Facts {
	return Facts{ReportID: p.ID, Author: Organizer, Note: p.Note}
}

func (p CountAdded) apply(state *State, at time.Time) {
	state.storeReport(Report{
		ID: p.ID, Kind: ReportCount, Judge: Organizer, Number: p.Number, Time: at, RecordedAt: at, Pieces: p.Pieces, Mode: p.Mode,
	})
}
