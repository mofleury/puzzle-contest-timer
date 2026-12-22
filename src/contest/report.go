package contest

import (
	"cmp"
	"slices"
	"time"
)

const (
	ReportFinish = "finish"
	ReportCount  = "count"
)

// Report is a finish or a count as it now stands, its cancel and the organizer's decisions applied. RecordedNumber and
// TapTime stay as first recorded.
type Report struct {
	ID, Kind string
	Judge    string
	// Version is what a decision about the report as it now stands must name.
	Version        string
	Number         int
	RecordedNumber int
	// Time is the finish time, or when a count was made.
	Time time.Time
	// TapTime is a finish's only; for one added by hand, the time the organizer gave.
	TapTime time.Time
	// TimeChanged tells a time adjusted by the judge or corrected, even back to its first value.
	TimeChanged bool
	// PhoneTapTime, ClockGap and NextClockGap are as in FinishRecorded.
	PhoneTapTime           time.Time
	ClockGap, NextClockGap ClockGap
	// UncertainTime tells a finish time possibly corrected with a wrong clock gap. A time the organizer corrected is
	// certain, unless it is the recorded one put back by an Undo.
	UncertainTime bool
	// RecordedAt is the laptop time of the event that recorded the report.
	RecordedAt time.Time
	// Pieces and Mode are a count's only.
	Pieces int
	Mode   string

	Discarded, Cancelled, Accepted bool
}

// PiecesPlaced is the pieces entered if placed, else the round's total minus the pieces remaining, never below 0.
func (r Report) PiecesPlaced(pieceTotal int) int {
	if r.Mode == CountPlaced {
		return r.Pieces
	}
	return max(pieceTotal-r.Pieces, 0)
}

// Report finds a finish or count, whether or not it still counts.
func (s State) Report(id string) (Report, bool) {
	report, ok := s.reports[id]
	return report, ok
}

// Reports are all the finishes and counts, those that no longer count included, by laptop time, ties by ID.
func (s State) Reports() []Report {
	return s.sortedReports(
		func(Report) bool { return true },
		func(r Report) time.Time { return r.RecordedAt },
	)
}

// LiveFinishes are the finishes neither cancelled by their judge nor discarded, by finish time, ties by ID. A cancel
// wins over every decision.
func LiveFinishes(state State) []Report {
	return state.liveReports(ReportFinish)
}

// LiveCounts are the counts not discarded, by the time they were made, ties by ID.
func LiveCounts(state State) []Report {
	return state.liveReports(ReportCount)
}

func (s State) liveReports(kind string) []Report {
	return s.sortedReports(
		func(r Report) bool { return r.Kind == kind && !r.Cancelled && !r.Discarded },
		func(r Report) time.Time { return r.Time },
	)
}

func (s State) sortedReports(keep func(Report) bool, by func(Report) time.Time) []Report {
	var kept []Report
	for _, r := range s.reports {
		if keep(r) {
			kept = append(kept, r)
		}
	}
	slices.SortFunc(kept, func(a, b Report) int { return cmp.Or(by(a).Compare(by(b)), cmp.Compare(a.ID, b.ID)) })
	return kept
}

// storeReport keeps a report as recorded; Build applies the cancels and decisions once all events are known.
func (s *State) storeReport(r Report) {
	if s.reports == nil {
		s.reports = map[string]Report{}
	}
	r.Version, r.RecordedNumber = r.ID, r.Number
	s.reports[r.ID] = r
}

// Elapsed is the time from the round's start to a finish time, to the whole second, never negative.
func Elapsed(round Round, finishTime time.Time) time.Duration {
	if !round.Started() {
		return 0
	}
	return max(finishTime.Sub(round.Start()), 0).Truncate(time.Second)
}
