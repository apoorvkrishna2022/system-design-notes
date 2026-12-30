package main

import (
	"errors"
	"sync"
)

// TopUp is delivered at least once, so the same ID can arrive again.
type TopUp struct {
	MessageID string
	Cents     int
}

var ErrCrash = errors.New("consumer crashed before acknowledging")

// Wallet stands for a database holding the balance and a processed-message table.
type Wallet struct {
	mu        sync.Mutex
	balance   int
	processed map[string]bool
}

func NewWallet() *Wallet { return &Wallet{processed: map[string]bool{}} }

func (w *Wallet) Balance() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.balance
}

// ApplyNaive has no memory: every delivery adds money.
func (w *Wallet) ApplyNaive(m TopUp) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.balance += m.Cents
}

// ApplyTwoSteps remembers IDs but commits balance and ID separately. crash is
// called between the two commits, where a real process can die.
func (w *Wallet) ApplyTwoSteps(m TopUp, crash bool) error {
	w.mu.Lock()
	seen := w.processed[m.MessageID]
	if !seen {
		w.balance += m.Cents // commit 1
	}
	w.mu.Unlock()
	if crash {
		return ErrCrash
	}
	w.mu.Lock()
	w.processed[m.MessageID] = true // commit 2
	w.mu.Unlock()
	return nil
}

// Apply does check, effect and record as ONE atomic step: in SQL, one
// transaction with a unique constraint on message_id.
func (w *Wallet) Apply(m TopUp) (applied bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.processed[m.MessageID] {
		return false
	}
	w.balance += m.Cents
	w.processed[m.MessageID] = true
	return true
}
