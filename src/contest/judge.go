package contest

import (
	"cmp"
	"slices"
	"time"
)

// Judge messages are only stored by their apply, keyed by ID: the rebuild's order must not matter to them. Everything
// derived (live finishes, times, ranking) is computed over the whole state afterwards.

// Finish is a judge's finish message, kept with the phone's times. The organizer's corrections are filled in only on
// the finishes LiveFinishes returns; a corrected number of 0 means none, numbers being positive.
type Finish struct {
	FinishID        string
	Number          int
	TapTime         time.Time
	AdjustedTime    time.Time
	ClockGapMS      int
	Judge           string
	CorrectedNumber int
	CorrectedTime   time.Time
}

// Time is the finish time: the organizer's correction if any, else the judge's adjusted time, else the tap time.
func (f Finish) Time() time.Time {
	if !f.CorrectedTime.IsZero() {
		return f.CorrectedTime
	}
	if !f.AdjustedTime.IsZero() {
		return f.AdjustedTime
	}
	return f.TapTime
}

// CurrentNumber is the organizer's corrected number if any, else the number the judge entered.
func (f Finish) CurrentNumber() int {
	if f.CorrectedNumber != 0 {
		return f.CorrectedNumber
	}
	return f.Number
}

// Cancel is a judge's cancellation of a finish; it may be stored before its finish.
type Cancel struct {
	ID       string
	FinishID string
	Judge    string
}

type Count struct {
	ID        string
	Number    int
	Pieces    int
	Mode      string
	Judge     string
	CountedAt time.Time
}

const (
	CountPlaced    = "placed"
	CountRemaining = "remaining"
)

// PiecesPlaced is the pieces entered if placed, else the round's total minus the pieces remaining, never below 0.
func (c Count) PiecesPlaced(pieceTotal int) int {
	if c.Mode == CountPlaced {
		return c.Pieces
	}
	return max(pieceTotal-c.Pieces, 0)
}

type FinishRecorded struct {
	FinishID     string    `json:"finish_id"`
	Number       int       `json:"number"`
	TapTime      time.Time `json:"tap_time"`
	AdjustedTime time.Time `json:"adjusted_time,omitzero"`
	ClockGapMS   int       `json:"clock_gap_ms"`
	Judge        string    `json:"judge"`
}

func (FinishRecorded) Kind() string { return "finish_recorded" }

func (p FinishRecorded) apply(state *State, _ time.Time) {
	if state.Finishes == nil {
		state.Finishes = map[string]Finish{}
	}
	state.Finishes[p.FinishID] = Finish{
		FinishID:     p.FinishID,
		Number:       p.Number,
		TapTime:      p.TapTime,
		AdjustedTime: p.AdjustedTime,
		ClockGapMS:   p.ClockGapMS,
		Judge:        p.Judge,
	}
	storeMessage(state, p.FinishID, p)
}

type FinishCancelled struct {
	ID       string `json:"id"`
	FinishID string `json:"finish_id"`
	Judge    string `json:"judge"`
}

func (FinishCancelled) Kind() string { return "finish_cancelled" }

func (p FinishCancelled) apply(state *State, _ time.Time) {
	if state.Cancels == nil {
		state.Cancels = map[string]Cancel{}
	}
	state.Cancels[p.FinishID] = Cancel(p)
	storeMessage(state, p.ID, p)
}

type CountRecorded struct {
	ID        string    `json:"id"`
	Number    int       `json:"number"`
	Pieces    int       `json:"pieces"`
	Mode      string    `json:"mode"`
	Judge     string    `json:"judge"`
	CountedAt time.Time `json:"counted_at"`
}

func (CountRecorded) Kind() string { return "count_recorded" }

func (p CountRecorded) apply(state *State, _ time.Time) {
	if state.Counts == nil {
		state.Counts = map[string]Count{}
	}
	state.Counts[p.ID] = Count(p)
	storeMessage(state, p.ID, p)
}

// LiveFinishes are the finishes neither cancelled by their judge nor discarded, with the organizer's corrections, by
// finish time, ties by finish ID. A cancel wins over every decision.
func LiveFinishes(state State) []Finish {
	var live []Finish
	for id, f := range state.Finishes {
		d := state.Decisions[id]
		if _, cancelled := state.Cancels[id]; cancelled || d.Discarded.Value {
			continue
		}
		if d.Number.Made {
			f.CorrectedNumber = d.Number.Value
		}
		if d.Time.Made {
			f.CorrectedTime = d.Time.Value
		}
		live = append(live, f)
	}
	slices.SortFunc(live, func(a, b Finish) int {
		return cmp.Or(a.Time().Compare(b.Time()), cmp.Compare(a.FinishID, b.FinishID))
	})
	return live
}

// LiveCounts are the counts not discarded, by phone time, ties by ID.
func LiveCounts(state State) []Count {
	var live []Count
	for id, c := range state.Counts {
		if !state.Decisions[id].Discarded.Value {
			live = append(live, c)
		}
	}
	slices.SortFunc(live, func(a, b Count) int {
		return cmp.Or(a.CountedAt.Compare(b.CountedAt), cmp.Compare(a.ID, b.ID))
	})
	return live
}

// Elapsed is the time from the round's start to the finish, to the whole second, never negative.
func Elapsed(round Round, f Finish) time.Duration {
	if !round.Started() {
		return 0
	}
	return max(f.Time().Sub(round.Start()), 0).Truncate(time.Second)
}
