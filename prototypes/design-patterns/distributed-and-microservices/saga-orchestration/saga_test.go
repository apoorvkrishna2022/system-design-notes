package main

import (
	"errors"
	"slices"
	"testing"
)

func TestCompensatesInReverse(t *testing.T) {
	s := NewShop()
	s.NoCourier = true
	var trace []string
	o := &Orchestrator{Steps: s.Steps(func(m string) { trace = append(trace, m) }), Log: NewMemLog()}
	if o.Run("o") == nil {
		t.Fatal("want error")
	}
	want := []string{"reserve stock o", "charge card o", "refund card o", "release stock o"}
	if !slices.Equal(trace, want) {
		t.Fatal(trace)
	}
}

func TestResumeDoesNotRepeatCommittedSteps(t *testing.T) {
	s, log, n := NewShop(), NewMemLog(), 0
	count := func(string) { n++ }
	o := &Orchestrator{Steps: s.Steps(count), Log: log, CrashAfter: 1}
	if err := o.Run("o"); !errors.Is(err, ErrCrash) {
		t.Fatal(err)
	}
	o.CrashAfter = 0
	if err := o.Run("o"); err != nil || n != 3 || !s.Shipped["o"] {
		t.Fatal(err, n)
	}
}

func TestFailedCompensationIsRetried(t *testing.T) {
	fail := true
	o := &Orchestrator{Log: NewMemLog(), Steps: []Step{
		{"a", func(string) error { return nil }, func(string) error {
			if fail {
				return errors.New("down")
			}
			return nil
		}},
		{"b", func(string) error { return errors.New("no") }, nil},
	}}
	o.Run("x")
	if o.Log.Load("x").Finished {
		t.Fatal("must stay unfinished")
	}
	fail = false
	o.Run("x")
	if s := o.Log.Load("x"); !s.Finished || s.Done != 0 {
		t.Fatal(s)
	}
}

// A saga that rolled back must never be reported as successful, not even by the
// run that finishes the compensation after a failure or by a later rerun.
func TestResumedRollbackStillReportsFailure(t *testing.T) {
	down := true
	o := &Orchestrator{Log: NewMemLog(), Steps: []Step{
		{"a", func(string) error { return nil }, func(string) error {
			if down {
				return errors.New("down")
			}
			return nil
		}},
		{"b", func(string) error { return errors.New("no courier") }, nil},
	}}
	o.Run("x")
	down = false
	for range 2 { // the resume, then a rerun of the finished saga
		if err := o.Run("x"); err == nil || err.Error() != "b: no courier" {
			t.Fatalf("rolled-back saga reported %v", err)
		}
	}
}
