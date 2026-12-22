package contest

import "time"

// Organizer decisions act on one finish or count by its ID and are only stored by their apply; which ones are in effect
// is worked out once all are known, and flags and rankings read that. An item's version is the ID of its last correction,
// else its own ID. Each correction names the version it corrects, so an item's corrections form one chain and the last
// one gives the version, whatever the laptop's clock said. An acceptance or its withdrawal names the version it is about
// and has no effect on any other.

// Organizer is the judge of the finishes and counts the organizer adds by hand.
const Organizer = "organizer"

// Corrected is the organizer's value for a finish's number or time, if Made.
type Corrected[T any] struct {
	Made  bool
	Value T
}

// ItemDecisions are the organizer decisions in effect on one finish or count.
type ItemDecisions struct {
	Version   string
	Discarded bool
	Accepted  bool
	Number    Corrected[int]
	Time      Corrected[time.Time]
}

// Version is what a decision about the item as it is now must name; the item's own ID while nothing corrected it.
func (s State) Version(itemID string) string {
	if d, ok := s.Decisions[itemID]; ok {
		return d.Version
	}
	return itemID
}

func (s *State) storeDecision(itemID string, at time.Time, p Payload) {
	if s.decisionEvents == nil {
		s.decisionEvents = map[string][]Event{}
	}
	s.decisionEvents[itemID] = append(s.decisionEvents[itemID], Event{At: at, Payload: p})
}

func (s *State) applyDecisions() {
	for itemID, events := range s.decisionEvents {
		if s.Decisions == nil {
			s.Decisions = map[string]ItemDecisions{}
		}
		version, inEffect := decisionsInEffect(itemID, events)
		d := ItemDecisions{Version: version}
		for _, i := range inEffect {
			switch p := events[i].Payload.(type) {
			case FinishDiscarded, CountDiscarded:
				d.Discarded = true
			case ItemAccepted:
				d.Accepted = true
			case FinishNumberCorrected:
				d.Number = Corrected[int]{Made: true, Value: p.Number}
			case FinishTimeCorrected:
				d.Time = Corrected[time.Time]{Made: true, Value: p.Time}
			}
		}
		s.Decisions[itemID] = d
	}
}

// decisionsInEffect reads an item's events, given by laptop time, and gives the item's version and the position of the
// event in effect for each kind of decision. Discards and restores, and the acceptances and withdrawals of the current
// version, are settled by the latest.
func decisionsInEffect(itemID string, events []Event) (version string, inEffect map[string]int) {
	correctionOf := map[string]int{}
	for i, e := range events {
		if _, corrects, ok := correctionLink(e.Payload); ok {
			correctionOf[corrects] = i
		}
	}
	version, inEffect = itemID, map[string]int{}
	for {
		i, corrected := correctionOf[version]
		if !corrected {
			break
		}
		// Each link is followed once, so that a damaged log whose corrections loop still opens.
		delete(correctionOf, version)
		version, _, _ = correctionLink(events[i].Payload)
		inEffect[DecisionKind(events[i].Payload)] = i
	}
	for i, e := range events {
		switch p := e.Payload.(type) {
		case FinishDiscarded, FinishRestored, CountDiscarded, CountRestored:
			inEffect[DecisionDiscard] = i
		case ItemAccepted:
			if p.Version == version {
				inEffect[DecisionAccepted] = i
			}
		case ItemAcceptanceWithdrawn:
			if p.Version == version {
				inEffect[DecisionAccepted] = i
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

type FinishDiscarded struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishDiscarded) Kind() string { return "finish_discarded" }

func (p FinishDiscarded) apply(state *State, at time.Time) {
	state.storeDecision(p.FinishID, at, p)
}

type FinishRestored struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishRestored) Kind() string { return "finish_restored" }

func (p FinishRestored) apply(state *State, at time.Time) {
	state.storeDecision(p.FinishID, at, p)
}

type CountDiscarded struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountDiscarded) Kind() string { return "count_discarded" }

func (p CountDiscarded) apply(state *State, at time.Time) {
	state.storeDecision(p.CountID, at, p)
}

type CountRestored struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountRestored) Kind() string { return "count_restored" }

func (p CountRestored) apply(state *State, at time.Time) {
	state.storeDecision(p.CountID, at, p)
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

func (p FinishNumberCorrected) apply(state *State, at time.Time) {
	state.storeDecision(p.FinishID, at, p)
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

func (p FinishTimeCorrected) apply(state *State, at time.Time) {
	state.storeDecision(p.FinishID, at, p)
}

// ItemAccepted accepts one version of a late finish or an early count.
type ItemAccepted struct {
	ItemID  string `json:"item_id"`
	Version string `json:"version"`
	Note    string `json:"note,omitempty"`
}

func (ItemAccepted) Kind() string { return "item_accepted" }

func (p ItemAccepted) apply(state *State, at time.Time) {
	state.storeDecision(p.ItemID, at, p)
}

// ItemAcceptanceWithdrawn takes back the acceptance of one version of a late finish or an early count: it is flagged
// again.
type ItemAcceptanceWithdrawn struct {
	ItemID  string `json:"item_id"`
	Version string `json:"version"`
	Note    string `json:"note,omitempty"`
}

func (ItemAcceptanceWithdrawn) Kind() string { return "item_acceptance_withdrawn" }

func (p ItemAcceptanceWithdrawn) apply(state *State, at time.Time) {
	state.storeDecision(p.ItemID, at, p)
}

// FinishAdded is a finish the organizer records by hand; its finish ID is made by the caller.
type FinishAdded struct {
	FinishID string    `json:"finish_id"`
	Number   int       `json:"number"`
	Time     time.Time `json:"time"`
	Note     string    `json:"note,omitempty"`
}

func (FinishAdded) Kind() string { return "finish_added" }

func (p FinishAdded) apply(state *State, _ time.Time) {
	if state.Finishes == nil {
		state.Finishes = map[string]Finish{}
	}
	state.Finishes[p.FinishID] = Finish{FinishID: p.FinishID, Number: p.Number, TapTime: p.Time, Judge: Organizer}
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

func (p CountAdded) apply(state *State, at time.Time) {
	if state.Counts == nil {
		state.Counts = map[string]Count{}
	}
	state.Counts[p.ID] = Count{ID: p.ID, Number: p.Number, Pieces: p.Pieces, Mode: p.Mode, Judge: Organizer, CountedAt: at}
}
