package main

import (
	"errors"
	"sync"
	"testing"
)

func TestEveryItemExactlyOnceWithinBound(t *testing.T) {
	q := NewBoundedQueue[int](4)
	var producers, consumers sync.WaitGroup
	var mu sync.Mutex
	seen := map[int]int{}
	for range 4 {
		consumers.Go(func() {
			for v, ok := q.Get(); ok; v, ok = q.Get() {
				if q.Len() > 4 {
					t.Error("bound exceeded")
				}
				mu.Lock()
				seen[v]++
				mu.Unlock()
			}
		})
	}
	for p := range 4 {
		producers.Go(func() {
			for i := range 250 {
				if err := q.Put(p*250 + i); err != nil {
					t.Error(err)
				}
			}
		})
	}
	producers.Wait()
	q.Close()
	consumers.Wait()
	if len(seen) != 1000 {
		t.Fatalf("got %d distinct items", len(seen))
	}
	for v, n := range seen {
		if n != 1 {
			t.Fatalf("item %d seen %d times", v, n)
		}
	}
	if err := q.Put(1); !errors.Is(err, ErrClosed) {
		t.Fatal("put after close")
	}
}
