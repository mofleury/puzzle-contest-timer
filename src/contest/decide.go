package contest

import (
	"crypto/rand"
	"time"
)

// The organizer's decisions and additions by hand. Each is checked and recorded under one lock, so of several decisions
// about the same version only the first is recorded.

// Action is what a decision does; its value is also its name in the pages' addresses.
type Action string

const (
	Discard            Action = "discard"
	Restore            Action = "restore"
	Accept             Action = "accept"
	WithdrawAcceptance Action = "unaccept"
	CorrectNumber      Action = "correct-number"
	CorrectTime        Action = "correct-time"
)

// RefusedStale is the refusal of a decision about another version than the report's current one.
const RefusedStale = "report_stale"

// Decision is what the organizer decides about one report.
type Decision struct {
	Action Action
	// Version is the version decided about. Discard and Restore are about the whole report and ignore it.
	Version string
	Number  int
	// TimeOfDay is a finish time as typed, HH:MM:SS or HH:MM. Time, when set, is used instead: an Undo puts back the exact
	// time.
	TimeOfDay string
	Time      time.Time
	Note      string
}

// Decided is what a decision or an addition did.
type Decided struct {
	// Report is the report as it stands after it.
	Report Report
	// Elapsed is a finish's elapsed time. HasElapsed is false when there is none to tell: a count, a number of no team, a
	// round not started, or a finish before its round's start.
	Elapsed    time.Duration
	HasElapsed bool
	// Undo is the decision about the same report that undoes this one, nil when there is none.
	Undo *Decision
}

// Decide records a decision about the report, or gives the Refusal why not.
func (s *Store) Decide(reportID string, d Decision) (Decided, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	report, ok := s.state.Report(reportID)
	if !ok {
		return Decided{}, refuse("report_unknown")
	}
	payload, undo, err := s.state.decisionOn(report, d)
	if err != nil {
		return Decided{}, err
	}
	if payload.Facts().Decision != DecisionDiscard && d.Version != report.Version {
		return Decided{}, refuse(RefusedStale)
	}
	return s.recordDecided(report.ID, payload, undo)
}

// decisionOn gives the event of a decision and the decision that undoes it.
func (s State) decisionOn(report Report, d Decision) (Payload, *Decision, error) {
	isFinish := report.Kind == ReportFinish
	switch d.Action {
	case Discard:
		undo := &Decision{Action: Restore}
		if isFinish {
			return FinishDiscarded{FinishID: report.ID, Note: d.Note}, undo, nil
		}
		return CountDiscarded{CountID: report.ID, Note: d.Note}, undo, nil
	case Restore:
		if isFinish {
			return FinishRestored{FinishID: report.ID, Note: d.Note}, nil, nil
		}
		return CountRestored{CountID: report.ID, Note: d.Note}, nil, nil
	case Accept:
		return ReportAccepted{ReportID: report.ID, Version: d.Version, Note: d.Note},
			&Decision{Action: WithdrawAcceptance, Version: d.Version}, nil
	case WithdrawAcceptance:
		return ReportAcceptanceWithdrawn{ReportID: report.ID, Version: d.Version, Note: d.Note}, nil, nil
	case CorrectNumber:
		if !isFinish {
			return nil, nil, refuse("report_not_finish")
		}
		if d.Number <= 0 {
			return nil, nil, refuse("report_number")
		}
		version := rand.Text()
		return FinishNumberCorrected{ID: version, FinishID: report.ID, Corrects: d.Version, Number: d.Number, Note: d.Note},
			&Decision{Action: CorrectNumber, Version: version, Number: report.Number}, nil
	case CorrectTime:
		if !isFinish {
			return nil, nil, refuse("report_not_finish")
		}
		finishTime := d.Time
		if finishTime.IsZero() {
			typed, ok := closestTimeOfDay(s.finishReference(report.Number, report.RecordedAt), d.TimeOfDay)
			if !ok {
				return nil, nil, refuse("report_time")
			}
			finishTime = typed
		}
		version := rand.Text()
		return FinishTimeCorrected{ID: version, FinishID: report.ID, Corrects: d.Version, Time: finishTime, Note: d.Note},
			&Decision{Action: CorrectTime, Version: version, Time: report.Time}, nil
	}
	return nil, nil, refuse("report_unknown")
}

// AddFinish records a finish the organizer gives by hand, its time as typed.
func (s *Store) AddFinish(number int, timeOfDay, note string) (Decided, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if number <= 0 {
		return Decided{}, refuse("add_number")
	}
	finishTime, ok := closestTimeOfDay(s.state.finishReference(number, s.now()), timeOfDay)
	if !ok {
		return Decided{}, refuse("add_time")
	}
	id := rand.Text()
	return s.recordDecided(id, FinishAdded{FinishID: id, Number: number, Time: finishTime, Note: note}, &Decision{Action: Discard})
}

// AddCount records a count the organizer gives by hand.
func (s *Store) AddCount(number, pieces int, mode, note string) (Decided, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case number <= 0:
		return Decided{}, refuse("add_number")
	case pieces < 0:
		return Decided{}, refuse("add_pieces")
	case mode != CountPlaced && mode != CountRemaining:
		return Decided{}, refuse("add_mode")
	}
	id := rand.Text()
	return s.recordDecided(id, CountAdded{ID: id, Number: number, Pieces: pieces, Mode: mode, Note: note}, &Decision{Action: Discard})
}

// CorrectStart replaces the start of a round that has started, its new time as typed.
func (s *Store) CorrectStart(roundID, timeOfDay, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	round, ok := s.state.round(roundID)
	if !ok {
		return refuse("round_unknown")
	}
	if !round.Started() {
		return refuse("start_not_started")
	}
	start, ok := closestTimeOfDay(round.Start(), timeOfDay)
	if !ok {
		return refuse("start_time")
	}
	_, err := s.recordAll([]Payload{RoundStartCorrected{RoundID: roundID, StartedAt: start, Note: note}})
	return err
}

func (s *Store) recordDecided(reportID string, payload Payload, undo *Decision) (Decided, error) {
	if _, err := s.recordAll([]Payload{payload}); err != nil {
		return Decided{}, err
	}
	report, _ := s.state.Report(reportID)
	decided := Decided{Report: report, Undo: undo}
	round, ok := s.state.roundOfNumber(report.Number)
	if ok && round.Started() && report.Kind == ReportFinish && !report.Time.Before(round.Start()) {
		decided.Elapsed, decided.HasElapsed = Elapsed(round, report.Time), true
	}
	return decided, nil
}
