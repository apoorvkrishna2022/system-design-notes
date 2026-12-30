// Package domain holds the wallet's entities and rules. All money is integer
// cents. It imports only the hash building block.
package domain

import (
	"errors"
	"fmt"
	"slices"
)

// Domain errors.
var (
	ErrFunds     = errors.New("insufficient funds")
	ErrNoAccount = errors.New("no such account")
	ErrLocked    = errors.New("row is locked by another transaction")
	ErrSuspended = errors.New("branch already cancelled: late request rejected")
	ErrReused    = errors.New("transaction id reused for a different transfer")
	ErrInvalid   = errors.New("invalid transfer")
)

// Leg is one account's change. The legs of a transfer sum to zero.
type Leg struct {
	Account string `json:"account"`
	Delta   int64  `json:"delta"`
}

// Move is the common two-leg transfer.
func Move(from, to string, cents int64) []Leg { return []Leg{{from, -cents}, {to, cents}} }

// Normalize validates legs and returns a copy with the debits first.
func Normalize(legs []Leg) ([]Leg, error) {
	var sum int64
	seen := map[string]bool{}
	for _, l := range legs {
		if seen[l.Account] || l.Delta == 0 || l.Delta > 1e15 || l.Delta < -1e15 {
			return nil, fmt.Errorf("%w: each leg needs a distinct account and a sane non-zero amount", ErrInvalid)
		}
		seen[l.Account] = true
		sum += l.Delta
	}
	if sum != 0 || len(legs) < 2 {
		return nil, fmt.Errorf("%w: legs must sum to zero", ErrInvalid)
	}
	out := slices.Clone(legs)
	slices.SortStableFunc(out, func(a, b Leg) int {
		return int(max(-1, min(1, a.Delta)) - max(-1, min(1, b.Delta)))
	})
	return out, nil
}

// Protocol selects the distributed transaction technique.
type Protocol string

// Protocols.
const (
	TwoPC Protocol = "2pc"
	TCC   Protocol = "tcc"
	Saga  Protocol = "saga"
)

// Status of a global transaction.
const (
	Pending    = "PENDING"    // no decision yet
	Committing = "COMMITTING" // decided, phase two may be incomplete
	Aborting   = "ABORTING"
	Committed  = "COMMITTED"
	Aborted    = "ABORTED"
)

// Record is a row of the coordinator's transaction log.
type Record struct {
	ID       string
	Protocol Protocol
	Legs     []Leg
	Status   string
	Done     int    // saga: number of steps completed
	Reason   string // why it aborted
}

// Finished reports whether nothing is left to do.
func (r Record) Finished() bool { return r.Status == Committed || r.Status == Aborted }

// Outcome is nil for a committed transfer.
func (r Record) Outcome() error {
	switch r.Status {
	case Committed:
		return nil
	case Aborted:
		return fmt.Errorf("transfer aborted: %s", r.Reason)
	}
	return fmt.Errorf("transfer still %s", r.Status)
}
