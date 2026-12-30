package main

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

var ErrBudget = errors.New("retry budget exhausted")

// Permanent marks errors that will fail the same way every time (bad request).
type Permanent struct{ Err error }

func (p Permanent) Error() string { return p.Err.Error() }
func (p Permanent) Unwrap() error { return p.Err }

type Policy struct {
	Attempts  int           // total tries, including the first
	Base, Cap time.Duration // backoff grows from Base, never above Cap
	Jitter    bool
	Budget    *Budget // optional, shared by all callers of one dependency
}

// Delay is the wait before retry number n (0 = first retry): Base*2^n capped.
// With "full jitter" the wait is uniform in [0, that], which spreads out
// clients that all failed at the same instant.
func (p Policy) Delay(n int, random func(int64) int64) time.Duration {
	d := p.Base
	for i := 0; i < n && d < p.Cap; i++ {
		d *= 2
	}
	d = min(d, p.Cap)
	if p.Jitter && d > 0 {
		if random == nil {
			random = rand.Int64N
		}
		d = time.Duration(random(int64(d) + 1))
	}
	return d
}

// Do calls op until it succeeds, fails permanently, or runs out of attempts,
// budget or context. op must be idempotent.
func (p Policy) Do(ctx context.Context, op func(context.Context) error) error {
	if p.Budget != nil {
		p.Budget.Deposit()
	}
	var err error
	for n := 0; ; n++ {
		if err = op(ctx); err == nil {
			return nil
		}
		var perm Permanent
		if errors.As(err, &perm) || n+1 >= p.Attempts {
			return err
		}
		if p.Budget != nil && !p.Budget.Withdraw() {
			return errors.Join(ErrBudget, err)
		}
		select {
		case <-time.After(p.Delay(n, nil)):
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		}
	}
}

// Budget is a token bucket that caps retries as a fraction of real traffic.
// Each request earns Ratio tokens; each retry spends one. During a full outage
// load is therefore about (1+Ratio)x instead of Attempts x.
type Budget struct {
	mu           sync.Mutex
	tokens       float64
	Ratio, Limit float64
}

func NewBudget(ratio, limit float64) *Budget {
	return &Budget{tokens: limit, Ratio: ratio, Limit: limit}
}

func (b *Budget) Deposit() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens = min(b.tokens+b.Ratio, b.Limit)
}

func (b *Budget) Withdraw() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
