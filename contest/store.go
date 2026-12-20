package contest

import (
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

// Store is the one entry point of every data change: Record logs the event, then rebuilds the state.
type Store struct {
	mu     sync.RWMutex
	log    Appender
	now    func() time.Time
	events []Event
	state  State
}

// Open rebuilds the state from the lines already logged.
func Open(log Appender, lines []json.RawMessage, now func() time.Time) (*Store, error) {
	events := make([]Event, 0, len(lines))
	for i, line := range lines {
		e, err := Decode(line)
		if err != nil {
			return nil, fmt.Errorf("event log line %d: %w", i+1, err)
		}
		events = append(events, e)
	}
	return &Store{log: log, now: now, events: events, state: Rebuild(events)}, nil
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
	s.state = Rebuild(s.events)
	return event, nil
}

// RecordAll logs the payloads in order with one write and sync and one rebuild: all of them are recorded or, on error,
// none are.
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
	events := make([]Event, len(payloads))
	lines := make([]json.RawMessage, len(payloads))
	for i, payload := range payloads {
		events[i] = Event{At: s.now(), Payload: payload}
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
	s.state = Rebuild(s.events)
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
