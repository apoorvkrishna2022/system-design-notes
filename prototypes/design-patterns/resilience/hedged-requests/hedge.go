package main

import (
	"context"
	"errors"
	"time"
)

// Hedge calls replica 0; if it has not answered after delay (or it fails), it
// also calls the next one. The first success wins and the rest are cancelled.
// Only safe for idempotent operations, because several may execute.
func Hedge[T any](ctx context.Context, delay time.Duration, replicas ...func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // cancels the losers

	type result struct {
		v   T
		err error
	}
	results := make(chan result, len(replicas)) // losers never block
	launched := 0
	launch := func() {
		call := replicas[launched]
		launched++
		go func() {
			v, err := call(ctx)
			results <- result{v, err}
		}()
	}

	var zero T
	var errs error
	if len(replicas) == 0 {
		return zero, errors.New("no replicas")
	}
	launch()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	for failed := 0; ; {
		select {
		case <-timer.C:
			if launched < len(replicas) {
				launch()
				timer.Reset(delay)
			}
		case r := <-results:
			if r.err == nil {
				return r.v, nil
			}
			errs = errors.Join(errs, r.err)
			if failed++; failed == len(replicas) {
				return zero, errs
			}
			if launched < len(replicas) {
				launch() // no point waiting out the delay
				timer.Reset(delay)
			}
		case <-ctx.Done():
			return zero, ctx.Err()
		}
	}
}
