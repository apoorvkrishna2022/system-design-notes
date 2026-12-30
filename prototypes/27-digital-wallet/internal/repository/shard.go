// Package repository holds the storage interfaces and their implementations.
//
// shard.go: a Shard stands for one database partition. Each method is one LOCAL
// ACID transaction (the shard mutex). Nothing makes two shards change together:
// that is the job of the coordinator in package service. Shard state survives
// coordinator crashes, like a real database would.
package repository

import (
	"sync"

	"prototypes/27-digital-wallet/internal/domain"
)

// AccountShard is what a participant database must offer each protocol.
type AccountShard interface {
	Open(account string, cents int64)
	Balance(account string) (int64, bool)
	Total() int64

	// 2PC
	Prepare(tx, account string, delta int64) error
	Finish(tx, account string, commit bool)
	// TC/C
	Try(tx, account string, delta int64) error
	Confirm(tx, account string)
	Cancel(tx, account string, delta int64)
	// Saga
	Apply(tx, account string, delta int64) error
	Compensate(tx, account string)
}

// branchState is a row of the phase status (fence) table.
type branchState int

const (
	branchPrepared  branchState = iota + 1 // 2PC: locked, not yet visible
	branchTried                            // TC/C: reservation committed
	branchDone                             // committed / confirmed / applied
	branchCancelled                        // aborted / cancelled / compensated
)

type branch struct {
	state branchState
	delta int64
}

type branchKey struct{ tx, account string }

// Shard holds balances in cents plus its lock and phase tables.
type Shard struct {
	mu       sync.Mutex
	balances map[string]int64
	locks    map[string]string // account -> owning tx (2PC)
	branches map[branchKey]branch
}

var (
	_ AccountShard = (*Shard)(nil)
	_ AccountShard = (*UnfencedShard)(nil)
)

// NewShard returns an empty shard.
func NewShard() *Shard {
	return &Shard{balances: map[string]int64{}, locks: map[string]string{}, branches: map[branchKey]branch{}}
}

// Open creates an account with a starting balance.
func (s *Shard) Open(account string, cents int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.balances[account] = cents
}

// Balance reads one account.
func (s *Shard) Balance(account string) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.balances[account]
	return v, ok
}

// Total sums every balance on this shard.
func (s *Shard) Total() (t int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.balances {
		t += v
	}
	return
}

// check validates that a change could be applied. Caller holds mu.
func (s *Shard) check(account string, delta int64) error {
	bal, ok := s.balances[account]
	if !ok {
		return domain.ErrNoAccount
	}
	if bal+delta < 0 {
		return domain.ErrFunds
	}
	return nil
}

// Prepare locks the row and promises that Finish(commit) will succeed. The lock
// is held until the coordinator says what to do: this is why 2PC blocks.
func (s *Shard) Prepare(tx, account string, delta int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	if b, ok := s.branches[k]; ok {
		if b.state == branchCancelled {
			return domain.ErrSuspended
		}
		return nil
	}
	if owner, ok := s.locks[account]; ok && owner != tx {
		return domain.ErrLocked
	}
	if err := s.check(account, delta); err != nil {
		return err
	}
	s.locks[account] = tx
	s.branches[k] = branch{branchPrepared, delta}
	return nil
}

// Finish commits or aborts a prepared branch. Safe to repeat.
func (s *Shard) Finish(tx, account string, commit bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	b, ok := s.branches[k]
	if !ok {
		s.branches[k] = branch{state: branchCancelled}
		return
	}
	if b.state != branchPrepared {
		return
	}
	b.state = branchCancelled
	if commit {
		s.balances[account] += b.delta
		b.state = branchDone
	}
	s.branches[k] = b
	delete(s.locks, account)
}

// Try reserves. Only deductions change the balance here: money leaves A before
// it appears at C, so nobody can spend money that might be taken back.
func (s *Shard) Try(tx, account string, delta int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	if b, ok := s.branches[k]; ok {
		if b.state == branchCancelled {
			return domain.ErrSuspended // Cancel overtook Try
		}
		return nil // duplicate Try
	}
	if _, locked := s.locks[account]; locked {
		return domain.ErrLocked // 2PC has promised this row
	}
	if err := s.check(account, min(delta, 0)); err != nil {
		return err
	}
	s.balances[account] += min(delta, 0)
	s.branches[k] = branch{branchTried, delta}
	return nil
}

// Confirm makes credits visible. Debits were already applied by Try.
func (s *Shard) Confirm(tx, account string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	if b, ok := s.branches[k]; ok && b.state == branchTried {
		s.balances[account] += max(b.delta, 0)
		s.branches[k] = branch{branchDone, b.delta}
	}
}

// Cancel returns a reservation. If Try never arrived it only records that, so
// that a late Try is refused ("empty rollback" and "suspension").
func (s *Shard) Cancel(tx, account string, delta int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	b, ok := s.branches[k]
	switch {
	case !ok:
		s.branches[k] = branch{branchCancelled, delta}
	case b.state == branchTried:
		s.balances[account] -= min(b.delta, 0)
		s.branches[k] = branch{branchCancelled, b.delta}
	}
}

// Apply commits one saga step immediately; repeating it does nothing.
func (s *Shard) Apply(tx, account string, delta int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	if b, ok := s.branches[k]; ok {
		if b.state == branchCancelled {
			return domain.ErrSuspended
		}
		return nil
	}
	if _, locked := s.locks[account]; locked {
		return domain.ErrLocked
	}
	if err := s.check(account, delta); err != nil {
		return err
	}
	s.balances[account] += delta
	s.branches[k] = branch{branchDone, delta}
	return nil
}

// Compensate runs the reverse transaction if (and only if) the step happened.
func (s *Shard) Compensate(tx, account string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := branchKey{tx, account}
	b, ok := s.branches[k]
	if ok && b.state == branchDone {
		s.balances[account] -= b.delta
	}
	s.branches[k] = branch{branchCancelled, b.delta}
}

// UnfencedShard is the WRONG way, kept for comparison: its Cancel "undoes the
// debit" without asking the phase table whether the debit ever happened.
type UnfencedShard struct{ *Shard }

// Cancel refunds blindly.
func (s *UnfencedShard) Cancel(_, account string, delta int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.balances[account] -= min(delta, 0)
}
