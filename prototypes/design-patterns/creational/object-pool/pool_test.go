package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPoolNeverExceedsLimit(t *testing.T) {
	s := &Server{MaxConns: 4}
	p := NewPool(4, s.Dial)
	failed, _ := burst(200, func() error {
		c, err := p.Acquire(context.Background())
		if err != nil {
			return err
		}
		return p.Release(c)
	})
	if _, dials := s.Stats(); failed != 0 || dials > 4 {
		t.Fatal(failed, dials)
	}
	p.Close()
	if open, _ := s.Stats(); open != 0 {
		t.Fatal("leaked", open)
	}
}

func TestTimeoutDirtyBrokenDouble(t *testing.T) {
	s := &Server{MaxConns: 1}
	p := NewPool(1, s.Dial)
	a, _ := p.Acquire(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if _, err := p.Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	a.Broken = true
	p.Release(a)
	if err := p.Release(a); !errors.Is(err, ErrNotLeased) {
		t.Fatal(err)
	}
	b, _ := p.Acquire(context.Background())
	if a == b {
		t.Fatal("broken conn reused")
	}
}

func TestDialFailureDoesNotLeakSlot(t *testing.T) {
	s := &Server{MaxConns: 0}
	p := NewPool(1, s.Dial)
	for range 3 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, err := p.Acquire(ctx)
		cancel()
		if !errors.Is(err, ErrTooMany) {
			t.Fatal(err)
		}
	}
}
