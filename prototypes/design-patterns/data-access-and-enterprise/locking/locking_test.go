package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExactlyOneWinner(t *testing.T) {
	s, m := NewSeats(), NewLockManager(time.Now)
	if w := contend(100, func(u string) error { _, err := BookOptimistic(s, "o", u, nil); return err }); w != 1 {
		t.Fatal("optimistic", w)
	}
	if w := contend(100, func(u string) error { return BookPessimistic(context.Background(), m, s, "p", u) }); w != 1 {
		t.Fatal("pessimistic", w)
	}
}

func TestLeaseAndFence(t *testing.T) {
	now := time.Unix(0, 0)
	m := NewLockManager(func() time.Time { return now })
	a, _ := m.TryAcquire("k", "a", time.Second)
	if _, ok := m.TryAcquire("k", "b", time.Second); ok {
		t.Fatal("lock not exclusive")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if _, err := m.Acquire(ctx, "k", "b", time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	b, ok := m.TryAcquire("k", "b", time.Second)
	if !ok || b <= a {
		t.Fatal("expired lease not reusable")
	}
	m.Release("k", a) // the old holder must not free b's lock
	if _, ok := m.TryAcquire("k", "c", time.Second); ok {
		t.Fatal("stale release freed the lock")
	}
	s := NewSeats()
	if err := s.WriteFenced("k", "b", b); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFenced("k", "a", a); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
}
