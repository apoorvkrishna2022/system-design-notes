package main

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrLocked  = errors.New("row locked by an in-doubt transaction")
	ErrFunds   = errors.New("insufficient funds")
	ErrAborted = errors.New("transaction aborted")
	ErrCrash   = errors.New("coordinator crashed")
)

// Bank is a participant: it holds one account and at most one prepared change.
type Bank struct {
	mu      sync.Mutex
	Balance int
	txID    string // non-empty while prepared (the lock)
	delta   int
}

// Prepare is a vote. Saying yes is a PROMISE to commit if told to, so the row
// stays locked until the coordinator decides. A real database flushes this vote
// to disk first.
func (b *Bank) Prepare(tx string, delta int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.txID != "" {
		return ErrLocked
	}
	if b.Balance+delta < 0 {
		return ErrFunds
	}
	b.txID, b.delta = tx, delta
	return nil
}

// Finish applies or discards. It is idempotent so recovery may repeat it.
func (b *Bank) Finish(tx string, commit bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.txID != tx {
		return
	}
	if commit {
		b.Balance += b.delta
	}
	b.txID, b.delta = "", 0
}

func (b *Bank) InDoubt() bool { b.mu.Lock(); defer b.mu.Unlock(); return b.txID != "" }

type Change struct {
	Bank  *Bank
	Delta int
}

// Coordinator. decisions stands in for its durable log: writing "commit" there
// is the moment the transaction becomes committed.
type Coordinator struct {
	mu        sync.Mutex // one transaction at a time; guards both maps
	decisions map[string]bool
	pending   map[string][]Change
}

func NewCoordinator() *Coordinator {
	return &Coordinator{decisions: map[string]bool{}, pending: map[string][]Change{}}
}

type CrashPoint int

const (
	NoCrash CrashPoint = iota
	AfterPrepare
	AfterDecision
)

func (c *Coordinator) Run(tx string, crash CrashPoint, changes ...Change) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending[tx] = changes
	for _, ch := range changes { // phase 1
		if err := ch.Bank.Prepare(tx, ch.Delta); err != nil {
			c.finish(tx, false)
			return fmt.Errorf("%w: %w", ErrAborted, err)
		}
	}
	if crash == AfterPrepare {
		return ErrCrash
	}
	c.decisions[tx] = true
	if crash == AfterDecision {
		return ErrCrash
	}
	c.finish(tx, true) // phase 2
	return nil
}

func (c *Coordinator) finish(tx string, commit bool) {
	c.decisions[tx] = commit
	for _, ch := range c.pending[tx] {
		ch.Bank.Finish(tx, commit)
	}
	delete(c.pending, tx)
}

// Recover finishes every unfinished transaction from the log. No decision
// recorded means abort ("presumed abort").
func (c *Coordinator) Recover() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for tx := range c.pending {
		c.finish(tx, c.decisions[tx])
	}
}
