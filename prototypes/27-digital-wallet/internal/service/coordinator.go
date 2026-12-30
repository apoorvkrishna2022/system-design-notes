// Package service holds the transfer protocols and the event-sourced ledger. It
// depends on repository interfaces only.
//
// The coordinator drives a transfer across shards. Because it can die at any
// instant, it writes its intent and every decision to a durable transaction log
// BEFORE acting; a replacement reads the log and finishes the job. Every
// participant call is idempotent, so repeating it during recovery is safe.
package service

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/repository"
)

// Crash points for failure injection.
const (
	AfterPhase1   = "after-phase1"
	AfterDecision = "after-decision"
)

// ErrCrash reports an injected coordinator death.
var ErrCrash = errors.New("coordinator crashed")

// Router reaches the shard that holds an account, paying a network round trip.
type Router interface {
	Call(account string) repository.AccountShard
}

// Coordinator is stateless except for the transaction log.
type Coordinator struct {
	router Router
	log    repository.TxLog
	// CrashAt kills the coordinator at a named point. Set it only while no
	// transfer is running.
	CrashAt string
}

// NewCoordinator wires a coordinator.
func NewCoordinator(r Router, log repository.TxLog) *Coordinator {
	return &Coordinator{router: r, log: log}
}

// Transfer moves money using protocol p. id is the idempotency key.
func (c *Coordinator) Transfer(id string, p domain.Protocol, legs []domain.Leg) error {
	run, ok := map[domain.Protocol]func(domain.Record) error{
		domain.TwoPC: c.run2PC, domain.TCC: c.runTCC, domain.Saga: c.runSaga,
	}[p]
	if !ok || id == "" {
		return fmt.Errorf("%w: need a transaction id and protocol 2pc, tcc or saga", domain.ErrInvalid)
	}
	legs, err := domain.Normalize(legs)
	if err != nil {
		return err
	}
	r, existed := c.log.Claim(domain.Record{ID: id, Protocol: p, Legs: legs, Status: domain.Pending})
	if existed {
		if !slices.Equal(r.Legs, legs) {
			return domain.ErrReused
		}
		return r.Outcome()
	}
	return run(r)
}

// Recover finishes every unfinished transaction and reports what it did.
func (c *Coordinator) Recover() (actions []string) {
	c.CrashAt = ""
	for _, r := range c.log.Unfinished() {
		was := r.Status
		switch r.Protocol {
		case domain.TwoPC, domain.TCC:
			if r.Status == domain.Pending { // no decision was logged: presume abort
				r.Status, r.Reason = domain.Aborting, "coordinator crashed before deciding"
			}
			if r.Protocol == domain.TwoPC {
				_ = c.finish2PC(r)
			} else {
				_ = c.finishTCC(r)
			}
		case domain.Saga:
			_ = c.runSaga(r) // resume forward, or continue compensating
		}
		now, _ := c.log.Get(r.ID)
		actions = append(actions, fmt.Sprintf("%s: %s -> %s", r.ID, was, now.Status))
	}
	return
}

// parallel runs fn for every leg at once and returns the combined errors.
func parallel(legs []domain.Leg, fn func(domain.Leg) error) error {
	errs := make([]error, len(legs))
	var wg sync.WaitGroup
	for i, l := range legs {
		wg.Go(func() {
			if err := fn(l); err != nil {
				errs[i] = fmt.Errorf("%s: %w", l.Account, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// decide logs the outcome of phase one. This write is the commit point: once it
// is durable the result can never change.
func (c *Coordinator) decide(r domain.Record, phase1 error) (domain.Record, error) {
	if c.CrashAt == AfterPhase1 {
		return r, ErrCrash
	}
	r.Status = domain.Committing
	if phase1 != nil {
		r.Status, r.Reason = domain.Aborting, phase1.Error()
	}
	c.log.Save(r)
	if c.CrashAt == AfterDecision {
		return r, ErrCrash
	}
	return r, nil
}

// close records that phase two is complete.
func (c *Coordinator) close(r domain.Record) error {
	if r.Status == domain.Committing {
		r.Status = domain.Committed
	} else {
		r.Status = domain.Aborted
	}
	c.log.Save(r)
	return r.Outcome()
}
