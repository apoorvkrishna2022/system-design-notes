package service

// The sequencer is the single writer that turns concurrent requests into one
// ordered stream. It stamps a sequence number and a time, and logs the command
// BEFORE anyone acts on it.

import (
	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
)

// Sequencer assigns gap-free sequence numbers.
type Sequencer struct {
	log   repository.CommandLog
	clock func() int64
	next  uint64
}

// NewSequencer continues after whatever is already in the log.
func NewSequencer(log repository.CommandLog, clock func() int64) *Sequencer {
	return &Sequencer{log: log, clock: clock, next: uint64(len(log.From(1))) + 1}
}

// Stamp numbers, timestamps and persists a command. Not safe for concurrent use.
func (s *Sequencer) Stamp(c domain.Command) (domain.Command, error) {
	c.Seq, c.Time = s.next, s.clock()
	if err := s.log.Append(c); err != nil {
		return c, err
	}
	s.next++
	return c, nil
}
