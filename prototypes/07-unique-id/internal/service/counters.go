package service

import (
	"runtime"
	"sync/atomic"
)

// RacyCounter is a broken ticket server: it reads the counter and writes it
// back as two separate steps, like SELECT then UPDATE without a transaction.
// Each access is atomic (so it is not a memory data race) but the pair is not.
type RacyCounter struct{ v atomic.Int64 }

// Next often returns a number somebody else already got.
func (c *RacyCounter) Next() int64 {
	cur := c.v.Load()
	runtime.Gosched() // another caller reads the same value here
	c.v.Store(cur + 1)
	return cur + 1
}

// AutoIncrement is one master in multi-master replication: each of k databases
// increments by k, starting at its own offset.
type AutoIncrement struct{ next, step int64 }

// NewAutoIncrement starts at start and counts by step.
func NewAutoIncrement(start, step int64) *AutoIncrement { return &AutoIncrement{start, step} }

// Next returns the next value this master owns.
func (a *AutoIncrement) Next() int64 {
	v := a.next
	a.next += a.step
	return v
}
