package main

import (
	"context"
	"errors"
	"strconv"
	"time"
)

var ErrNoBudget = errors.New("rejected: not enough time budget left to do useful work")

// Encode turns the remaining budget into a wire header. A duration is sent, not
// an absolute time, because two machines' clocks never agree exactly.
func Encode(ctx context.Context) string {
	d, ok := ctx.Deadline()
	if !ok {
		return ""
	}
	return strconv.FormatInt(time.Until(d).Milliseconds(), 10)
}

// Decode rebuilds a context on the receiving side.
func Decode(parent context.Context, header string) (context.Context, context.CancelFunc) {
	ms, err := strconv.ParseInt(header, 10, 64)
	if err != nil {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, time.Duration(ms)*time.Millisecond)
}

// Admit fails fast if the step's typical cost no longer fits in the budget.
func Admit(ctx context.Context, cost time.Duration) error {
	if d, ok := ctx.Deadline(); ok && time.Until(d) < cost {
		return ErrNoBudget
	}
	return ctx.Err()
}
