package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNeverExceedsSize(t *testing.T) {
	s := NewSemaphore(3)
	var held atomic.Int64
	var wg sync.WaitGroup
	for i := range 200 {
		n := i%3 + 1
		wg.Go(func() {
			if err := s.Acquire(context.Background(), n); err != nil {
				t.Error(err)
				return
			}
			if held.Add(int64(n)) > 3 {
				t.Error("limit exceeded")
			}
			held.Add(int64(-n))
			s.Release(n)
		})
	}
	wg.Wait()
}

func TestCancelledHeavyWaiterUnblocksQueue(t *testing.T) {
	s := NewSemaphore(2)
	s.Acquire(context.Background(), 1)
	ctx, cancel := context.WithCancel(context.Background())
	heavy := make(chan error)
	go func() { heavy <- s.Acquire(ctx, 2) }()
	waitQueued(s, 1)
	light := make(chan error)
	go func() { light <- s.Acquire(context.Background(), 1) }()
	waitQueued(s, 2) // fits, but must wait its turn behind the heavy one
	cancel()
	if <-heavy == nil || <-light != nil {
		t.Fatal("heavy must fail, light must proceed")
	}
}

func waitQueued(s *Semaphore, n int) {
	for {
		s.mu.Lock()
		l := len(s.waiters)
		s.mu.Unlock()
		if l == n {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

// A permit granted at the very moment the waiter gives up must be handed back.
func TestCancelRacingGrantLeaksNothing(t *testing.T) {
	s := NewSemaphore(1)
	for range 5000 {
		if !s.TryAcquire(1) {
			t.Fatal("a permit leaked")
		}
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup
		wg.Go(func() {
			if s.Acquire(ctx, 1) == nil {
				s.Release(1)
			}
		})
		for queued := 0; queued == 0; {
			s.mu.Lock()
			queued = len(s.waiters)
			s.mu.Unlock()
		}
		wg.Go(cancel)
		s.Release(1)
		wg.Wait()
	}
}
