package main

import (
	"errors"
	"testing"
)

func TestFallRiseAndFailOpen(t *testing.T) {
	var aErr, bErr error
	lb := NewBalancer(2, 2,
		&Backend{Name: "a", Probe: func() error { return aErr }},
		&Backend{Name: "b", Probe: func() error { return bErr }})
	picks := func() map[string]int {
		m := map[string]int{}
		for range 10 {
			b, err := lb.Pick()
			if err != nil {
				t.Fatal(err)
			}
			m[b.Name]++
		}
		return m
	}
	down := errors.New("down")
	aErr = down
	lb.CheckOnce()
	if picks()["a"] == 0 {
		t.Fatal("one failure must not eject")
	}
	lb.CheckOnce()
	if picks()["a"] != 0 {
		t.Fatal("not ejected")
	}
	aErr = nil
	lb.CheckOnce()
	if picks()["a"] != 0 {
		t.Fatal("readmitted too early")
	}
	lb.CheckOnce()
	if picks()["a"] == 0 {
		t.Fatal("not readmitted")
	}
	aErr, bErr = down, down
	lb.CheckOnce()
	lb.CheckOnce()
	if m := picks(); m["a"] == 0 || m["b"] == 0 {
		t.Fatal("should fail open")
	}
}
