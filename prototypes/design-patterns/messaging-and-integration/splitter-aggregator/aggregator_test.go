package main

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAggregatesShuffledPartsInOrder(t *testing.T) {
	o := Order{"o", []string{"a", "b", "c", "d", "e"}}
	parts := Split(o)
	rand.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
	a := NewAggregator(time.Minute)
	for i, p := range parts {
		s, ok := a.Add(Result{Part: p}, time.Now())
		if ok != (i == len(parts)-1) {
			t.Fatalf("complete at %d", i)
		}
		if ok {
			var got []string
			for _, r := range s.Results {
				got = append(got, r.Item)
			}
			if !slices.Equal(got, o.Items) || s.Missing != nil {
				t.Fatal(got, s.Missing)
			}
		}
	}
}

func TestDuplicateDoesNotCompleteAndTimeoutReportsMissing(t *testing.T) {
	a := NewAggregator(time.Second)
	now := time.Unix(0, 0)
	p := Split(Order{"o", []string{"a", "b"}})
	a.Add(Result{Part: p[0]}, now)
	if _, ok := a.Add(Result{Part: p[0]}, now); ok {
		t.Fatal("duplicate completed the group")
	}
	out := a.Expire(now.Add(time.Second))
	if len(out) != 1 || !slices.Equal(out[0].Missing, []int{1}) {
		t.Fatalf("%+v", out)
	}
	if _, ok := a.Add(Result{Part: p[1]}, now); ok || a.Ignored != 2 {
		t.Fatal("latecomer must be ignored")
	}
}
