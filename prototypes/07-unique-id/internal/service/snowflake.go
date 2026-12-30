// Package service holds the ID generators. It reaches storage only through the
// repository interfaces.
package service

import (
	"fmt"
	"sync"
	"time"

	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/repository"
)

// RollbackPolicy says what to do when the clock reads earlier than the last
// timestamp already used.
type RollbackPolicy int

// The four policies.
const (
	Naive  RollbackPolicy = iota // trust the clock (WRONG: duplicates)
	Refuse                       // return an error until the clock catches up
	Wait                         // sleep it off if small, otherwise error
	Borrow                       // keep counting from the last timestamp
)

func (p RollbackPolicy) String() string {
	return [...]string{"naive", "refuse", "wait", "borrow"}[p]
}

// Generator mints Snowflake IDs for one (datacenter, machine) pair.
type Generator struct {
	mu          sync.Mutex // timestamp+sequence must change together
	clock       clock.Clock
	dc, machine int64
	policy      RollbackPolicy
	maxDrift    int64 // largest rollback that Wait/Borrow tolerate, ms
	lastMs      int64
	seq         int64
	state       repository.HighWaterRepository // optional: survives restarts
	reserved    int64                          // timestamps below this are recorded in state

	// counters for the demo
	SeqExhausted, Rollbacks int
}

// NewGenerator validates the node identity. If state is non-nil the generator
// refuses to reuse any timestamp an earlier process may have used.
func NewGenerator(dc, machine int, c clock.Clock, policy RollbackPolicy, state repository.HighWaterRepository) (*Generator, error) {
	if dc < 0 || dc > domain.MaxDC || machine < 0 || machine > domain.MaxMachine {
		return nil, fmt.Errorf("dc must be 0-%d and machine 0-%d", domain.MaxDC, domain.MaxMachine)
	}
	g := &Generator{clock: c, dc: int64(dc), machine: int64(machine),
		policy: policy, maxDrift: 1000, lastMs: -1, state: state}
	if state != nil {
		high, err := state.Load()
		if err != nil {
			return nil, err
		}
		if high > 0 {
			// Behave as if the previous process used every sequence number
			// up to the saved mark: the next ID must be strictly later.
			g.lastMs, g.seq, g.reserved = high, domain.MaxSeq, high
		}
	}
	return g, nil
}

// reserveAhead is how far in the future we persist, so that the disk is
// written about once a second rather than once per ID.
const reserveAhead = 1000

// Next returns a new ID.
func (g *Generator) Next() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.clock.NowMillis()
	if now < g.lastMs {
		g.Rollbacks++
		behind := g.lastMs - now
		switch g.policy {
		case Naive:
			// fall through and use the old time again
		case Refuse:
			return 0, fmt.Errorf("%w by %d ms", domain.ErrClockBackwards, behind)
		case Wait:
			if behind > g.maxDrift {
				return 0, fmt.Errorf("%w by %d ms (limit %d)", domain.ErrClockBackwards, behind, g.maxDrift)
			}
			for now < g.lastMs {
				g.clock.Sleep(time.Duration(g.lastMs-now) * time.Millisecond)
				now = g.clock.NowMillis()
			}
		case Borrow:
			if behind > g.maxDrift {
				return 0, fmt.Errorf("%w by %d ms (limit %d)", domain.ErrClockBackwards, behind, g.maxDrift)
			}
			now = g.lastMs // logical time never goes back
		}
	}

	if now == g.lastMs {
		g.seq = (g.seq + 1) & domain.MaxSeq
		if g.seq == 0 { // 4096 IDs used in this millisecond
			g.SeqExhausted++
			if g.policy == Borrow {
				now++ // take the next millisecond early
			} else {
				for now <= g.lastMs {
					g.clock.Sleep(100 * time.Microsecond)
					now = g.clock.NowMillis()
				}
			}
		}
	} else {
		g.seq = 0
	}
	g.lastMs = now

	if elapsed := now - domain.EpochMillis; elapsed < 0 || elapsed > domain.MaxTime {
		return 0, fmt.Errorf("timestamp %d outside the 41-bit range of this epoch", now)
	}
	if g.state != nil && now >= g.reserved {
		// Persist BEFORE handing out the ID (write-ahead).
		if err := g.state.Save(now + reserveAhead); err != nil {
			return 0, err
		}
		g.reserved = now + reserveAhead
	}
	return domain.Compose(now, g.dc, g.machine, g.seq), nil
}
