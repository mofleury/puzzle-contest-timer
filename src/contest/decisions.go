package contest

import "time"

// Organizer decisions act on one finish or count by its ID and are only stored by their apply; flags and rankings read
// them afterwards. For each kind of decision on an item the latest by laptop time wins: decide compares the times
// itself rather than trusting the rebuild's order, and equal times fall back to log order.

// Organizer is the judge of the finishes and counts the organizer adds by hand.
const Organizer = "organizer"

type Decision[T any] struct {
	Made  bool
	At    time.Time
	Note  string
	Value T
}

func (d *Decision[T]) decide(at time.Time, note string, value T) {
	if d.Made && at.Before(d.At) {
		return
	}
	*d = Decision[T]{Made: true, At: at, Note: note, Value: value}
}

// ItemDecisions are the current organizer decisions about one finish or count, one per kind.
type ItemDecisions struct {
	Discarded Decision[bool]
	Number    Decision[int]
	Time      Decision[time.Time]
	Accepted  Decision[bool]
}

func decide(state *State, itemID string, change func(*ItemDecisions)) {
	if state.Decisions == nil {
		state.Decisions = map[string]ItemDecisions{}
	}
	d := state.Decisions[itemID]
	change(&d)
	state.Decisions[itemID] = d
}

type FinishDiscarded struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishDiscarded) Kind() string { return "finish_discarded" }

func (p FinishDiscarded) apply(state *State, at time.Time) {
	decide(state, p.FinishID, func(d *ItemDecisions) { d.Discarded.decide(at, p.Note, true) })
}

type FinishRestored struct {
	FinishID string `json:"finish_id"`
	Note     string `json:"note,omitempty"`
}

func (FinishRestored) Kind() string { return "finish_restored" }

func (p FinishRestored) apply(state *State, at time.Time) {
	decide(state, p.FinishID, func(d *ItemDecisions) { d.Discarded.decide(at, p.Note, false) })
}

type CountDiscarded struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountDiscarded) Kind() string { return "count_discarded" }

func (p CountDiscarded) apply(state *State, at time.Time) {
	decide(state, p.CountID, func(d *ItemDecisions) { d.Discarded.decide(at, p.Note, true) })
}

type CountRestored struct {
	CountID string `json:"count_id"`
	Note    string `json:"note,omitempty"`
}

func (CountRestored) Kind() string { return "count_restored" }

func (p CountRestored) apply(state *State, at time.Time) {
	decide(state, p.CountID, func(d *ItemDecisions) { d.Discarded.decide(at, p.Note, false) })
}

type FinishNumberCorrected struct {
	FinishID string `json:"finish_id"`
	Number   int    `json:"number"`
	Note     string `json:"note,omitempty"`
}

func (FinishNumberCorrected) Kind() string { return "finish_number_corrected" }

func (p FinishNumberCorrected) apply(state *State, at time.Time) {
	decide(state, p.FinishID, func(d *ItemDecisions) { d.Number.decide(at, p.Note, p.Number) })
}

type FinishTimeCorrected struct {
	FinishID string    `json:"finish_id"`
	Time     time.Time `json:"time"`
	Note     string    `json:"note,omitempty"`
}

func (FinishTimeCorrected) Kind() string { return "finish_time_corrected" }

func (p FinishTimeCorrected) apply(state *State, at time.Time) {
	decide(state, p.FinishID, func(d *ItemDecisions) { d.Time.decide(at, p.Note, p.Time) })
}

// ItemAccepted accepts a late finish or an early count.
type ItemAccepted struct {
	ItemID string `json:"item_id"`
	Note   string `json:"note,omitempty"`
}

func (ItemAccepted) Kind() string { return "item_accepted" }

func (p ItemAccepted) apply(state *State, at time.Time) {
	decide(state, p.ItemID, func(d *ItemDecisions) { d.Accepted.decide(at, p.Note, true) })
}

// ItemAcceptanceWithdrawn takes back the acceptance of a late finish or an early count: it is flagged again.
type ItemAcceptanceWithdrawn struct {
	ItemID string `json:"item_id"`
	Note   string `json:"note,omitempty"`
}

func (ItemAcceptanceWithdrawn) Kind() string { return "item_acceptance_withdrawn" }

func (p ItemAcceptanceWithdrawn) apply(state *State, at time.Time) {
	decide(state, p.ItemID, func(d *ItemDecisions) { d.Accepted.decide(at, p.Note, false) })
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
