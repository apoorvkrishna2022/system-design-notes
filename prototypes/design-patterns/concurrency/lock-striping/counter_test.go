package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestNoLostUpdates(t *testing.T) {
	c := NewStriped(8)
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Go(func() { c.Inc(fmt.Sprint(i%10), nil) })
	}
	wg.Wait()
	for k := range 10 {
		if got := c.Get(fmt.Sprint(k)); got != 100 {
			t.Fatalf("key %d = %d", k, got)
		}
	}
}

func TestHashKnownValue(t *testing.T) {
	if fnv1a("a") != 0xe40c292c {
		t.Fatal(fnv1a("a"))
	}
}
