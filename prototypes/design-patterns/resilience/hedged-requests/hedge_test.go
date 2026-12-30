package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestHedge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sent.Store(0)
		start := time.Now()
		if _, err := Hedge(t.Context(), 30*time.Millisecond, replica(time.Second), replica(5*time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		if d := time.Since(start); d != 35*time.Millisecond || sent.Load() != 2 {
			t.Fatalf("took %v, sent %d", d, sent.Load())
		}
		sent.Store(0)
		_, _ = Hedge(t.Context(), 30*time.Millisecond, replica(time.Millisecond), replica(time.Millisecond))
		if sent.Load() != 1 {
			t.Fatal("fast primary must not be hedged")
		}
		boom := errors.New("boom")
		bad := func(context.Context) (string, error) { return "", boom }
		start = time.Now()
		if v, err := Hedge(t.Context(), time.Hour, bad, replica(time.Millisecond)); v == "" || err != nil || time.Since(start) != time.Millisecond {
			t.Fatal("failure should trigger the next replica at once")
		}
		if _, err := Hedge(t.Context(), time.Second, bad, bad); !errors.Is(err, boom) {
			t.Fatal(err)
		}
	})
}

func TestLoserIsCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cancelled := false
		slow := func(ctx context.Context) (string, error) {
			<-ctx.Done()
			cancelled = true
			return "", ctx.Err()
		}
		if _, err := Hedge(t.Context(), time.Millisecond, slow, replica(time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if !cancelled {
			t.Fatal("the losing request was left running")
		}
	})
}
