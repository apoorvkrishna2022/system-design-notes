package main

import (
	"errors"
	"maps"
	"sync"
)

var (
	ErrConflict = errors.New("row changed since it was read")
	ErrCrash    = errors.New("process crashed")
)

type Row struct {
	Value   int // wallet balance in cents, or units in stock
	Version int
}

// Change is one pending write. Expect is the version that was read
// (0 means "this row must not exist yet").
type Change struct {
	Key    string
	Value  int
	Expect int
	Delete bool
}

// Store stands in for a database. Apply is its transaction: all changes
// become visible together or none do.
type Store struct {
	mu   sync.Mutex
	rows map[string]Row
	// FailAfter > 0 injects a crash after that many changes were staged.
	FailAfter int
}

func NewStore(initial map[string]int) *Store {
	s := &Store{rows: map[string]Row{}}
	for k, v := range initial {
		s.rows[k] = Row{Value: v, Version: 1}
	}
	return s
}

func (s *Store) Get(key string) (Row, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rows[key]
	return r, ok
}

// Apply stages the changes on a shadow copy and swaps it in at the end. Real
// databases use a write-ahead log instead of copying, for the same guarantee.
func (s *Store) Apply(changes []Change) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := maps.Clone(s.rows)
	for i, c := range changes {
		if s.FailAfter > 0 && i == s.FailAfter {
			return ErrCrash // shadow copy is dropped: nothing happened
		}
		if next[c.Key].Version != c.Expect {
			return ErrConflict
		}
		if c.Delete {
			delete(next, c.Key)
		} else {
			next[c.Key] = Row{Value: c.Value, Version: c.Expect + 1}
		}
	}
	s.rows = next
	return nil
}
