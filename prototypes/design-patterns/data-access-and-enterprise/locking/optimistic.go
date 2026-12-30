package main

import (
	"errors"
	"sync"
)

var (
	ErrTaken    = errors.New("seat already booked")
	ErrConflict = errors.New("version conflict")
	ErrStale    = errors.New("stale lock token")
)

type Seat struct {
	Holder  string
	Version int
	Fence   uint64 // highest lock token that wrote this row
}

// Seats stands in for a table. The mutex protects single statements only,
// like a database does; it does not protect a read-then-write sequence.
type Seats struct {
	mu   sync.Mutex
	rows map[string]Seat
}

func NewSeats() *Seats { return &Seats{rows: map[string]Seat{}} }

func (s *Seats) Read(id string) Seat {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[id]
}

// Write overwrites blindly.
func (s *Seats) Write(id, holder string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[id] = Seat{Holder: holder, Version: s.rows[id].Version + 1}
}

// CompareAndSwap is UPDATE ... SET holder=?, version=version+1
// WHERE id=? AND version=?.
func (s *Seats) CompareAndSwap(id string, expect int, holder string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.rows[id]
	if r.Version != expect {
		return ErrConflict
	}
	r.Holder, r.Version = holder, expect+1
	s.rows[id] = r
	return nil
}

// BookOptimistic takes no lock while deciding. If someone else wrote in the
// meantime the swap fails, and it re-reads and decides again.
func BookOptimistic(s *Seats, id, user string, afterRead func()) (attempts int, err error) {
	for {
		attempts++
		seat := s.Read(id)
		if seat.Holder != "" {
			return attempts, ErrTaken
		}
		if afterRead != nil {
			afterRead()
		}
		if err := s.CompareAndSwap(id, seat.Version, user); !errors.Is(err, ErrConflict) {
			return attempts, err
		}
	}
}
