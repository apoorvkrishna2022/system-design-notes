package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestShutdownFinishesEverything(t *testing.T) {
	a := must(StartApp())
	paid, wg := traffic(a, 10)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := a.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if paid.Load() != 10 || a.Sent.Load() != 10 {
		t.Fatalf("paid=%d sent=%d", paid.Load(), a.Sent.Load())
	}
}

func TestDeadlineIsHonoured(t *testing.T) {
	a := must(StartApp())
	_, wg := traffic(a, 3)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if err := a.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	wg.Wait()
}
