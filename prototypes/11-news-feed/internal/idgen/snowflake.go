// Package idgen makes 64-bit, time-ordered ids without a central database
// (the "Snowflake" layout, chapter 7):
//
//	41 bits milliseconds since an epoch | 10 bits machine | 12 bits sequence
package idgen

import (
	"sync"
	"time"
)

const epochMillis = 1_735_689_600_000 // 2025-01-01 UTC

// Snowflake generates ids for one machine.
type Snowflake struct {
	mu      sync.Mutex
	machine uint64
	last    uint64
	seq     uint64
}

// New returns a generator for the given machine number (0..1023).
func New(machine uint64) *Snowflake { return &Snowflake{machine: machine & 1023} }

// Next returns an id larger than every id returned before.
func (s *Snowflake) Next() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := uint64(time.Now().UnixMilli() - epochMillis)
	if now < s.last { // the clock stepped backwards: never go back with it
		now = s.last
	}
	if now == s.last {
		s.seq = (s.seq + 1) & 4095
		if s.seq == 0 { // 4096 ids used in this millisecond: borrow the next
			now++
		}
	} else {
		s.seq = 0
	}
	s.last = now
	return now<<22 | s.machine<<12 | s.seq
}
