package contest

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"
)

// Appender stores event lines durably before returning, all or none; eventlog.Log is the real one.
type Appender interface {
	Append(line json.RawMessage) error
	AppendAll(lines []json.RawMessage) error
}

// SetupSaver replaces the saved setup with a new document, all or nothing; setupfile.File is the real one.
type SetupSaver interface {
	Save(doc json.RawMessage) error
}

// Store is the one entry point of every data change: Decide and its likes check and log an organizer's decision, Record
// logs any other event unchecked, ChangeSetup saves the setup, and each rebuilds the state. One lock covers them all, so
// a decision is checked against the state it changes, and a setup edit against the log as it is when saved.
type Store struct {
	mu     sync.RWMutex
	log    Appender
	saver  SetupSaver
	now    func() time.Time
	setup  Setup
	events []Event
	state  State
}

// Open builds the state from the saved setup, nil when there is none yet, and the lines already logged.
func Open(log Appender, lines []json.RawMessage, saver SetupSaver, setupDoc json.RawMessage, now func() time.Time) (*Store, error) {
	setup, err := DecodeSetup(setupDoc)
	if err != nil {
		return nil, err
	}
	events := make([]Event, 0, len(lines))
	for i, line := range lines {
		e, err := Decode(line)
		if err != nil {
			return nil, fmt.Errorf("event log line %d: %w", i+1, err)
		}
		events = append(events, e)
	}
	return &Store{log: log, saver: saver, now: now, setup: setup, events: events, state: Build(setup, events)}, nil
}

// ChangeSetup saves the setup change makes from a copy of the current one, once the rules accept it, and returns the
// new state. A Refusal, or change's own error, leaves everything as it was.
func (s *Store) ChangeSetup(change func(Setup) (Setup, error)) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := change(s.setup.clone())
	if err != nil {
		return State{}, err
	}
	next.ContestID = s.setup.ContestID
	if next.ContestID == "" {
		next.ContestID = rand.Text()
	}
	if err := next.check(); err != nil {
		return State{}, err
	}
	if err := checkEdit(s.setup, next, s.state); err != nil {
		return State{}, err
	}
	doc, err := EncodeSetup(next)
	if err != nil {
		return State{}, err
	}
	if err := s.saver.Save(doc); err != nil {
		return State{}, err
	}
	s.setup = next.clone()
	s.state = Build(s.setup, s.events)
	return s.state, nil
}

// Setup is a copy of the current setup, free to change.
func (s *Store) Setup() Setup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.setup.clone()
}

// Record stamps the payload with the laptop time and returns once the event is on disk and in the state.
func (s *Store) Record(payload Payload) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event := Event{At: s.now(), Payload: payload}
	line, err := Encode(event)
	if err != nil {
		return Event{}, err
	}
	if err := s.log.Append(line); err != nil {
		return Event{}, err
	}
	s.events = append(s.events, event)
	s.state = Build(s.setup, s.events)
	return event, nil
}

// RecordAll logs the payloads in order, stamped with one same time, with one write and sync and one rebuild: all of them
// are recorded or, on error, none are.
func (s *Store) RecordAll(payloads ...Payload) ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recordAll(payloads)
}

// RecordFrom records, like RecordAll, the payloads decide picks from the current state, with no other change in
// between; it returns the state once they are on disk. Nothing is written when decide picks none.
func (s *Store) RecordFrom(decide func(State) []Payload) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	payloads := decide(s.state)
	if len(payloads) == 0 {
		return s.state, nil
	}
	if _, err := s.recordAll(payloads); err != nil {
		return State{}, err
	}
	return s.state, nil
}

func (s *Store) recordAll(payloads []Payload) ([]Event, error) {
	at := s.now()
	events := make([]Event, len(payloads))
	lines := make([]json.RawMessage, len(payloads))
	for i, payload := range payloads {
		events[i] = Event{At: at, Payload: payload}
		line, err := Encode(events[i])
		if err != nil {
			return nil, err
		}
		lines[i] = line
	}
	if err := s.log.AppendAll(lines); err != nil {
		return nil, err
	}
	s.events = append(s.events, events...)
	s.state = Build(s.setup, s.events)
	return events, nil
}

func (s *Store) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// Events are the logged events in log order, with their laptop times: what the organizer's activity views read.
func (s *Store) Events() []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.events)
}
