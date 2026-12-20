// Package contest is the pure model of a contest: events in, state out. It touches no file.
package contest

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

// Event is something that happened, stamped with the laptop time at which it was logged.
type Event struct {
	At      time.Time
	Payload Payload
}

// Payload is what one kind of event says. Each kind is a struct with JSON tags, a Kind and its effect on the state.
type Payload interface {
	Kind() string
	apply(state *State, at time.Time)
}

// payloadKinds lists every kind of event that can be read back from the log.
var payloadKinds = indexByKind(
	ContestCreated{},
	ScreenKeyCreated{},
	RoundAdded{},
	TeamAdded{},
	RoundStarted{},
	FinishRecorded{},
	FinishCancelled{},
	CountRecorded{},
	RoundStartCorrected{},
	FinishDiscarded{},
	FinishRestored{},
	CountDiscarded{},
	CountRestored{},
	FinishNumberCorrected{},
	FinishTimeCorrected{},
	ItemAccepted{},
	FinishAdded{},
	CountAdded{},
	JudgePinSet{},
	JudgeSignedIn{},
	JudgeSignedOut{},
)

type ContestCreated struct {
	Name string `json:"name"`
	Date string `json:"date"`
}

func (ContestCreated) Kind() string { return "contest_created" }

func (p ContestCreated) apply(state *State, _ time.Time) {
	state.Contest = Contest{Name: p.Name, Date: p.Date}
}

type RoundAdded struct {
	RoundID          string `json:"round_id"`
	Name             string `json:"name"`
	PieceTotal       int    `json:"piece_total"`
	TimeLimitSeconds int    `json:"time_limit_seconds"`
}

func (RoundAdded) Kind() string { return "round_added" }

func (p RoundAdded) apply(state *State, _ time.Time) {
	state.Rounds = append(state.Rounds, Round{
		ID:         p.RoundID,
		Name:       p.Name,
		PieceTotal: p.PieceTotal,
		TimeLimit:  time.Duration(p.TimeLimitSeconds) * time.Second,
	})
}

type TeamAdded struct {
	Number  int    `json:"number"`
	Names   string `json:"names"`
	RoundID string `json:"round_id"`
}

func (TeamAdded) Kind() string { return "team_added" }

func (p TeamAdded) apply(state *State, _ time.Time) {
	state.Teams = append(state.Teams, Team{Number: p.Number, Names: p.Names, RoundID: p.RoundID})
}

// RoundStarted takes its start from the event's laptop time. A second press of Start does not move the start.
type RoundStarted struct {
	RoundID string `json:"round_id"`
}

func (RoundStarted) Kind() string { return "round_started" }

func (p RoundStarted) apply(state *State, at time.Time) {
	for i := range state.Rounds {
		if state.Rounds[i].ID == p.RoundID && state.Rounds[i].StartedAt.IsZero() {
			state.Rounds[i].StartedAt = at
		}
	}
}

// RoundStartCorrected replaces the start of a round that has started; the latest correction by laptop time wins.
type RoundStartCorrected struct {
	RoundID   string    `json:"round_id"`
	StartedAt time.Time `json:"started_at"`
	Note      string    `json:"note"`
}

func (RoundStartCorrected) Kind() string { return "round_start_corrected" }

func (p RoundStartCorrected) apply(state *State, _ time.Time) {
	for i := range state.Rounds {
		if state.Rounds[i].ID == p.RoundID && state.Rounds[i].Started() {
			state.Rounds[i].StartedAt = p.StartedAt
			state.Rounds[i].StartCorrected = true
			state.Rounds[i].StartNote = p.Note
		}
	}
}

type envelope struct {
	At   time.Time       `json:"at"`
	Kind string          `json:"kind"`
	Data json.RawMessage `json:"data"`
}

// Encode gives an event's line in the log: {"at": laptop time, "kind": ..., "data": the payload}.
func Encode(event Event) (json.RawMessage, error) {
	data, err := json.Marshal(event.Payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{At: event.At, Kind: event.Payload.Kind(), Data: data})
}

func Decode(line json.RawMessage) (Event, error) {
	var e envelope
	if err := json.Unmarshal(line, &e); err != nil {
		return Event{}, err
	}
	prototype, ok := payloadKinds[e.Kind]
	if !ok {
		return Event{}, fmt.Errorf("unknown event kind %q", e.Kind)
	}
	payload := reflect.New(reflect.TypeOf(prototype))
	if err := json.Unmarshal(e.Data, payload.Interface()); err != nil {
		return Event{}, fmt.Errorf("event kind %q: %w", e.Kind, err)
	}
	return Event{At: e.At, Payload: payload.Elem().Interface().(Payload)}, nil
}

func indexByKind(payloads ...Payload) map[string]Payload {
	byKind := make(map[string]Payload, len(payloads))
	for _, p := range payloads {
		byKind[p.Kind()] = p
	}
	return byKind
}
