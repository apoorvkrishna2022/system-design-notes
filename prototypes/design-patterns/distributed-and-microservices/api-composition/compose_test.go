package main

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestCompose(t *testing.T) {
	r := &Restaurants{Names: map[string]string{"r1": "A"}}
	orders := []Order{{"o1", "r1"}, {"o2", "r1"}}
	if got := ComposeNaive(context.Background(), orders, r); r.Calls.Load() != 2 || got[1].Restaurant != "A" {
		t.Fatal(r.Calls.Load(), got)
	}
	r.Calls.Store(0)
	if got := ComposeBatched(context.Background(), orders, r); r.Calls.Load() != 1 || got[1].Restaurant != "A" {
		t.Fatal(r.Calls.Load(), got)
	}
	r.Down = true
	if got := ComposeBatched(context.Background(), orders, r); len(got) != 2 || got[0].Restaurant != "(name unavailable)" {
		t.Fatal(got)
	}
	var n atomic.Int32
	Parallel(func() { n.Add(1) }, func() { n.Add(1) })
	if n.Load() != 2 {
		t.Fatal("parallel did not wait")
	}
}
