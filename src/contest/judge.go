package contest

import "time"

// Judge messages are only stored by their apply, keyed by ID: the rebuild's order must not matter to them. What depends
// on several events (cancels, decisions, flags, ranking) is worked out once all of them are applied.

// Cancel is a judge's cancellation of a finish; it may be stored before its finish.
type Cancel struct {
	ID       string
	FinishID string
	Judge    string
}

const (
	CountPlaced    = "placed"
	CountRemaining = "remaining"
)

type FinishRecorded struct {
	FinishID     string    `json:"finish_id"`
	Number       int       `json:"number"`
	TapTime      time.Time `json:"tap_time"`
	AdjustedTime time.Time `json:"adjusted_time,omitzero"`
	ClockGapMS   int       `json:"clock_gap_ms"`
	Judge        string    `json:"judge"`
}

func (FinishRecorded) Kind() string { return "finish_recorded" }

func (p FinishRecorded) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: p.Judge}
}

// FinishTime is the finish time as recorded: the one the judge adjusted, else the tap.
func (p FinishRecorded) FinishTime() time.Time {
	if p.AdjustedTime.IsZero() {
		return p.TapTime
	}
	return p.AdjustedTime
}

func (p FinishRecorded) apply(state *State, at time.Time) {
	state.storeReport(Report{
		ID: p.FinishID, Kind: ReportFinish, Judge: p.Judge, Number: p.Number, Time: p.FinishTime(), TapTime: p.TapTime,
		TimeChanged: !p.AdjustedTime.IsZero(), RecordedAt: at,
	})
	storeMessage(state, p.FinishID, p)
}

type FinishCancelled struct {
	ID       string `json:"id"`
	FinishID string `json:"finish_id"`
	Judge    string `json:"judge"`
}

func (FinishCancelled) Kind() string { return "finish_cancelled" }

func (p FinishCancelled) Facts() Facts {
	return Facts{ReportID: p.FinishID, Author: p.Judge}
}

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

func (p CountRecorded) Facts() Facts {
	return Facts{ReportID: p.ID, Author: p.Judge}
}

func (p CountRecorded) apply(state *State, at time.Time) {
	state.storeReport(Report{
		ID: p.ID, Kind: ReportCount, Judge: p.Judge, Number: p.Number, Time: p.CountedAt, RecordedAt: at, Pieces: p.Pieces, Mode: p.Mode,
	})
	storeMessage(state, p.ID, p)
}
