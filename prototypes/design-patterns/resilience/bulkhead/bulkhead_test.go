package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestIsolation(t *testing.T) {
	shared := New(20)
	if _, _, paid := scenario(shared, shared); paid != 0 {
		t.Fatalf("shared pool: paid=%d, expected starvation", paid)
	}
	hung, rejected, paid := scenario(New(5), New(15))
	if hung != 5 || rejected != 45 || paid != 20 {
		t.Fatalf("hung=%d rejected=%d paid=%d", hung, rejected, paid)
	}
}

func TestDoWaitsThenGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1)
		go func() { _ = b.TryDo(func() error { time.Sleep(time.Second); return nil }) }()
		synctest.Wait()
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()
		if err := b.Do(ctx, func() error { return nil }); !errors.Is(err, ErrFull) {
			t.Fatalf("got %v", err)
		}
		if err := b.Do(t.Context(), func() error { return nil }); err != nil {
			t.Fatalf("got %v", err)
		}
		if b.InUse() != 0 {
			t.Fatal("slot leaked")
		}
	})
}
