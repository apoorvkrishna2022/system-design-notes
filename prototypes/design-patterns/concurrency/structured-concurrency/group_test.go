package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestFirstErrorCancelsSiblings(t *testing.T) {
	g, ctx := WithContext(context.Background(), 0)
	boom := errors.New("boom")
	var cancelled atomic.Int64
	for range 5 {
		g.Go(func() error { <-ctx.Done(); cancelled.Add(1); return ctx.Err() })
	}
	g.Go(func() error { return boom })
	if err := g.Wait(); !errors.Is(err, boom) || cancelled.Load() != 5 {
		t.Fatal(err, cancelled.Load())
	}
}

func TestLimitAndPanic(t *testing.T) {
	g, _ := WithContext(context.Background(), 3)
	var now atomic.Int64
	for i := range 50 {
		g.Go(func() error {
			if now.Add(1) > 3 {
				t.Error("limit exceeded")
			}
			now.Add(-1)
			if i == 7 {
				panic("x")
			}
			return nil
		})
	}
	if g.Wait() == nil {
		t.Fatal("panic must surface")
	}
}
