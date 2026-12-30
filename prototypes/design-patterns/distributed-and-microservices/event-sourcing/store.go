package main

import (
	"errors"
	"sync"
)

type Kind string

const (
	Deposited Kind = "Deposited"
	Withdrawn Kind = "Withdrawn"
)

type Event struct {
	Version int // position in this account's stream, starting at 1
	Kind    Kind
	Paise   int
}

var (
	ErrConflict     = errors.New("version conflict")
	ErrInsufficient = errors.New("insufficient funds")
)

// EventStore is append-only. Stands in for EventStoreDB or a table with a
// unique (stream, version) key.
type EventStore struct {
	mu      sync.Mutex
	streams map[string][]Event
}

func NewEventStore() *EventStore { return &EventStore{streams: map[string][]Event{}} }

// Append succeeds only if nobody appended since the caller read the stream
// (optimistic concurrency). This is what stops double spending.
func (s *EventStore) Append(id string, expected int, e Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.streams[id]) != expected {
		return ErrConflict
	}
	e.Version = expected + 1
	s.streams[id] = append(s.streams[id], e)
	return nil
}

// Load returns events after version `after`.
func (s *EventStore) Load(id string, after int) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.streams[id][min(after, len(s.streams[id])):]...)
}
