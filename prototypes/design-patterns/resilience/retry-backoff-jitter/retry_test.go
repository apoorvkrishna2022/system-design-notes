package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("down")

func TestDelayDoublesAndCaps(t *testing.T) {
	p := Policy{Base: time.Second, Cap: 5 * time.Second}
	for n, want := range []time.Duration{1, 2, 4, 5, 5} {
		if got := p.Delay(n, nil); got != want*time.Second {
			t.Errorf("Delay(%d)=%v want %vs", n, got, want)
		}
	}
	p.Jitter = true
	for range 100 {
		if d := p.Delay(1, nil); d < 0 || d > 2*time.Second {
			t.Fatalf("jittered delay %v out of range", d)
		}
	}
}

func TestDo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls, start := 0, time.Now()
		p := Policy{Attempts: 3, Base: time.Second, Cap: time.Minute}
		err := p.Do(t.Context(), func(context.Context) error { calls++; return errDown })
		if !errors.Is(err, errDown) || calls != 3 || time.Since(start) != 3*time.Second {
			t.Fatalf("err=%v calls=%d took=%v", err, calls, time.Since(start))
		}
		calls = 0
		_ = p.Do(t.Context(), func(context.Context) error { calls++; return Permanent{errDown} })
		if calls != 1 {
			t.Fatal("permanent error was retried")
		}
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		err = p.Do(ctx, func(context.Context) error { return errDown })
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestBudgetLimitsRetries(t *testing.T) {
	calls := 0
	p := Policy{Attempts: 5, Budget: NewBudget(0, 2)}
	for range 3 {
		_ = p.Do(t.Context(), func(context.Context) error { calls++; return errDown })
	}
	if calls != 5 { // 3 first tries + only 2 budgeted retries
		t.Fatalf("calls=%d want 5", calls)
	}
}
