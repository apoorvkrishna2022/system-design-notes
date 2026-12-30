package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleLeaderAndTakeover(t *testing.T) {
	r, now := &LeaseRepository{}, time.Unix(0, 0)
	var winners atomic.Int32
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, ok := r.TryAcquire(fmt.Sprint(i), now, time.Second); ok {
				winners.Add(1)
			}
		})
	}
	wg.Wait()
	if winners.Load() != 1 {
		t.Fatal(winners.Load())
	}
	l, ok := r.TryAcquire("new", now.Add(time.Second), time.Second)
	if !ok || l.Term != 2 {
		t.Fatal(l, ok)
	}
	if l, _ := r.TryAcquire("new", now.Add(1500*time.Millisecond), time.Second); l.Term != 2 {
		t.Fatal("renewal must not change the term")
	}
}
