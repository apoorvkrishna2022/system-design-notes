package main

import (
	"sync"
	"testing"
	"time"
)

func TestOneExecutionWhileInFlight(t *testing.T) {
	var g Group[int]
	release, started := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	runs := 0
	wg.Go(func() {
		g.Do("k", func() (int, error) { runs++; close(started); <-release; return 1, nil })
	})
	<-started
	for range 50 {
		wg.Go(func() {
			// A straggler arriving after release would run its own fn, so it
			// returns the same value and counts nothing shared.
			v, _, _ := g.Do("k", func() (int, error) { return 1, nil })
			if v != 1 {
				t.Error(v)
			}
		})
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if runs != 1 {
		t.Fatal(runs)
	}
}

func TestPanicDoesNotStrandKey(t *testing.T) {
	var g Group[int]
	if _, _, err := g.Do("k", func() (int, error) { panic("x") }); err == nil {
		t.Fatal("want error")
	}
	if v, shared, err := g.Do("k", func() (int, error) { return 2, nil }); v != 2 || shared || err != nil {
		t.Fatal(v, shared, err)
	}
}
