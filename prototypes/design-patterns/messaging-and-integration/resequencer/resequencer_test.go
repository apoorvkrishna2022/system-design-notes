package main

import (
	"math/rand/v2"
	"testing"
)

func TestAnyArrivalOrderIsReleasedInOrder(t *testing.T) {
	for range 200 {
		var in []Event
		for _, a := range []string{"x", "y"} {
			for seq := 1; seq <= 20; seq++ {
				in = append(in, Event{Account: a, Seq: seq})
			}
		}
		in = append(in, in[:5]...) // duplicates
		rand.Shuffle(len(in), func(i, j int) { in[i], in[j] = in[j], in[i] })
		r := New(100)
		next := map[string]int{"x": 1, "y": 1}
		for _, e := range in {
			for _, o := range r.Push(e) {
				if o.Seq != next[o.Account] {
					t.Fatalf("%s: got %d want %d", o.Account, o.Seq, next[o.Account])
				}
				next[o.Account]++
			}
		}
		if next["x"] != 21 || next["y"] != 21 || r.Gaps != nil {
			t.Fatal(next, r.Gaps)
		}
	}
}

func TestGapIsSkippedWhenBufferFills(t *testing.T) {
	r := New(2)
	r.Push(Event{Account: "a", Seq: 3})
	r.Push(Event{Account: "a", Seq: 4})
	out := r.Push(Event{Account: "a", Seq: 5})
	if len(out) != 3 || out[0].Seq != 3 || len(r.Gaps) != 1 {
		t.Fatalf("%v %v", out, r.Gaps)
	}
	if r.Push(Event{Account: "a", Seq: 1}) != nil {
		t.Fatal("late event must be ignored")
	}
}
