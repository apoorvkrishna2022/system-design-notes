package agentkit

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrBudget means a limit was reached and the agent must stop.
var ErrBudget = errors.New("budget exhausted")

// Limits bounds a whole run. Zero means the default, never "unlimited".
type Limits struct {
	MaxCalls  int // model calls, default 10
	MaxTokens int // tokens across all calls, default 200000
}

// Budget is the guard against an agent that never finishes. Share one among all
// agents of a run. Safe for concurrent use.
type Budget struct {
	mu     sync.Mutex
	limits Limits
	calls  int
	usage  Usage
}

// NewBudget applies defaults to unset limits.
func NewBudget(l Limits) *Budget {
	if l.MaxCalls <= 0 {
		l.MaxCalls = 10
	}
	if l.MaxTokens <= 0 {
		l.MaxTokens = 200_000
	}
	return &Budget{limits: l}
}

// Spend reserves one call (or one loop step), failing if a limit is reached.
func (b *Budget) Spend() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.calls >= b.limits.MaxCalls {
		return fmt.Errorf("%w: %d calls used", ErrBudget, b.calls)
	}
	if t := b.usage.Total(); t >= b.limits.MaxTokens {
		return fmt.Errorf("%w: %d of %d tokens used", ErrBudget, t, b.limits.MaxTokens)
	}
	b.calls++
	return nil
}

// Record adds the tokens a call used.
func (b *Budget) Record(u Usage) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.usage = b.usage.Add(u)
}

// Used returns the calls made and tokens spent so far.
func (b *Budget) Used() (calls int, usage Usage) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls, b.usage
}

// String summarises the spend for the end of a demo.
func (b *Budget) String() string {
	calls, u := b.Used()
	return fmt.Sprintf("%d/%d model calls, %d/%d tokens (%d in, %d out)",
		calls, b.limits.MaxCalls, u.Total(), b.limits.MaxTokens, u.InputTokens, u.OutputTokens)
}

// Limit wraps a model so that every call is charged to the budget. The token
// limit is checked before a call, so the last call may overshoot it.
func Limit(m Model, b *Budget) Model { return limited{m, b} }

type limited struct {
	m Model
	b *Budget
}

func (l limited) Complete(ctx context.Context, req Request) (*Response, error) {
	if err := l.b.Spend(); err != nil {
		return nil, err
	}
	resp, err := l.m.Complete(ctx, req)
	if err != nil {
		return nil, err
	}
	l.b.Record(resp.Usage)
	return resp, nil
}
