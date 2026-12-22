// Package contest is the pure model of a contest: setup and events in, state out. It touches no file.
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

// Payload is what one kind of event says. Each kind is a struct with JSON tags, a Kind, its Facts and its effect on the
// state.
type Payload interface {
	Kind() string
	Facts() Facts
	apply(state *State, at time.Time)
}

// Facts are what every event can be asked, whatever its kind; empty where it has none.
type Facts struct {
	// ReportID is the finish or count the event is about: the one it records, cancels or decides on.
	ReportID string
	// RoundID is the round the event itself names; the round of a report follows from its number.
	RoundID string
	// Author is who made the event: a judge's ID, or Organizer.
	Author string
	Note   string
	// Decision is the kind of decision the event makes about its report.
	Decision string
}

// payloadKinds lists every kind of event that can be read back from the log.
var payloadKinds = indexByKind(
	ScreenKeyCreated{},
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
	ReportAccepted{},
	ReportAcceptanceWithdrawn{},
	FinishAdded{},
	CountAdded{},
	JudgePinSet{},
	JudgeSignedIn{},
	JudgeSignedOut{},
)

// RoundStarted takes its start from the event's laptop time. A second press of Start does not move the start.
type RoundStarted struct {
	RoundID string `json:"round_id"`
}

func (RoundStarted) Kind() string { return "round_started" }

func (p RoundStarted) Facts() Facts {
	return Facts{RoundID: p.RoundID, Author: Organizer}
}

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

func (p RoundStartCorrected) Facts() Facts {
	return Facts{RoundID: p.RoundID, Author: Organizer, Note: p.Note}
}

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

// Encode gives an event's line in the log: {"at": laptop time, "kind": ..., "data": the payload}. It refuses a payload
// that Decode could not read back: once written, it would keep the contest from opening.
func Encode(event Event) (json.RawMessage, error) {
	kind := event.Payload.Kind()
	if reflect.TypeOf(payloadKinds[kind]) != reflect.TypeOf(event.Payload) {
		return nil, fmt.Errorf("event kind %q (%T) cannot be read back", kind, event.Payload)
	}
	data, err := json.Marshal(event.Payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{At: event.At, Kind: kind, Data: data})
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
