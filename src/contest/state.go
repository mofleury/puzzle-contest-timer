package contest

import (
	"slices"
	"time"
)

// State is the setup plus everything the events say. A State is never modified once built: it is shared between readers.
type State struct {
	ContestID string
	ScreenKey string

	Contest Contest
	Rounds  []Round
	Teams   []Team

	Cancels map[string]Cancel

	reports        map[string]Report
	decisionEvents map[string][]Event

	JudgePin string
	Judges   map[string]Judge
	// Messages are the judges' finishes, cancels and counts by their own ID.
	Messages map[string]Payload
}

type Contest struct {
	Name string `json:"name"`
}

type Round struct {
	ID         string
	Name       string
	PieceTotal int
	TimeLimit  time.Duration
	StartedAt  time.Time

	StartCorrected bool
	StartNote      string
}

func (r Round) Started() bool { return !r.StartedAt.IsZero() }

func (r Round) Start() time.Time { return r.StartedAt }

// SharesCountdown tells whether both rounds, started, show the same time left at any moment.
func (r Round) SharesCountdown(other Round) bool {
	return r.Started() && r.StartedAt.Equal(other.StartedAt) && r.TimeLimit == other.TimeLimit
}

// LimitEnd is when the time limit is reached, zero while the round is not started.
func (r Round) LimitEnd() time.Time {
	if !r.Started() {
		return time.Time{}
	}
	return r.StartedAt.Add(r.TimeLimit)
}

type Stage string

const (
	StageWaiting Stage = "waiting"
	StageRunning Stage = "running"
	StageOver    Stage = "over"
)

// Stage is where the round is at a given moment; it is over from the very moment its time limit is reached.
func (r Round) Stage(at time.Time) Stage {
	switch {
	case !r.Started():
		return StageWaiting
	case at.Before(r.LimitEnd()):
		return StageRunning
	default:
		return StageOver
	}
}

func (s State) round(id string) (Round, bool) {
	i := slices.IndexFunc(s.Rounds, func(r Round) bool { return r.ID == id })
	if i < 0 {
		return Round{}, false
	}
	return s.Rounds[i], true
}

// roundOfNumber finds the round of the team with this number.
func (s State) roundOfNumber(number int) (Round, bool) {
	i := slices.IndexFunc(s.Teams, func(t Team) bool { return t.Number == number })
	if i < 0 {
		return Round{}, false
	}
	return s.round(s.Teams[i].RoundID)
}

type Team struct {
	Number int
	// Name is the team name: the one the organizer gave, else its members' names.
	Name    string
	Members []string
	RoundID string
}

// Build applies the events to the setup in the order of their laptop time, never of their position in the log;
// events logged at the same time keep their log order. Decisions about a finish or a count take effect once all events
// are applied, since a chain of corrections may run against the laptop time.
func Build(setup Setup, events []Event) State {
	ordered := slices.Clone(events)
	slices.SortStableFunc(ordered, func(a, b Event) int { return a.At.Compare(b.At) })
	state := stateOf(setup)
	for _, e := range ordered {
		e.Payload.apply(&state, e.At)
	}
	state.settleReports()
	return state
}
