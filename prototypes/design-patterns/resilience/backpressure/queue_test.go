package main

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
)

func TestFIFOAcrossGrowth(t *testing.T) {
	q := NewQueue[int](0)
	next := 0
	for i := range 100 {
		_ = q.Put(i)
		if i%3 == 0 {
			if v, _ := q.Get(); v != next {
				t.Fatalf("got %d want %d", v, next)
			}
			next++
		}
	}
	q.Close()
	for v, ok := q.Get(); ok; v, ok = q.Get() {
		if v != next {
			t.Fatalf("got %d want %d", v, next)
		}
		next++
	}
	if next != 100 {
		t.Fatal("lost items")
	}
}

func TestPutBlocksWhenFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue[int](1)
		_ = q.Put(1)
		var mu sync.Mutex
		done := false
		go func() {
			_ = q.Put(2)
			mu.Lock()
			done = true
			mu.Unlock()
		}()
		check := func(want bool) {
			synctest.Wait()
			mu.Lock()
			defer mu.Unlock()
			if done != want {
				t.Fatalf("producer done=%v", done)
			}
		}
		// sync.Cond waits count as "durably blocked", so Wait returns here.
		check(false)
		if !errors.Is(q.TryPut(3), ErrFull) {
			t.Fatal("want ErrFull")
		}
		q.Get()
		check(true)
	})
}

func TestCloseWakesBlockedProducer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue[int](1)
		_ = q.Put(1)
		errc := make(chan error)
		go func() { errc <- q.Put(2) }()
		synctest.Wait()
		q.Close()
		if err := <-errc; !errors.Is(err, ErrClosed) {
			t.Fatal(err)
		}
	})
}
