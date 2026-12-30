package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrTimeout tells the caller "outcome unknown": the work may still have happened.
var ErrTimeout = errors.New("timeout: outcome unknown")

// Call runs fn with a time limit.
//
// Two things make it safe:
//  1. ctx is cancelled at the limit, so a cooperative fn stops working.
//  2. The result channel has capacity 1, so a fn that ignores ctx can still
//     send its late result and exit instead of blocking forever (a leak).
//
// Go cannot kill a goroutine: an fn that ignores ctx keeps consuming resources.
func Call[T any](ctx context.Context, limit time.Duration, fn func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	type result struct {
		v   T
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := fn(ctx)
		done <- result{v, err}
	}()

	var zero T
	select {
	case r := <-done:
		// fn may itself have noticed the expired ctx and returned first.
		if errors.Is(r.err, context.DeadlineExceeded) {
			return zero, fmt.Errorf("%w (%w)", ErrTimeout, r.err)
		}
		return r.v, r.err
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return zero, fmt.Errorf("%w (%w)", ErrTimeout, ctx.Err())
		}
		return zero, ctx.Err() // the caller cancelled; not a timeout
	}
}
