package dag

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestDependenciesRetriesAndGiveUp(t *testing.T) {
	var aDone, bDone atomic.Bool
	var fails atomic.Int32
	tasks := []Task{
		{Name: "c", Deps: []string{"a", "b"}, Run: func() error {
			if !aDone.Load() || !bDone.Load() {
				return errors.New("ran too early")
			}
			return nil
		}},
		{Name: "a", Run: func() error { aDone.Store(true); return nil }},
		{Name: "b", Run: func() error {
			if fails.Add(1) < 3 {
				return errors.New("transient")
			}
			bDone.Store(true)
			return nil
		}},
	}
	s := Scheduler{Workers: 4, MaxAttempts: 3, Backoff: time.Millisecond}
	rep, err := s.Run(tasks)
	if err != nil || rep.Retries != 2 || rep.Done != 3 {
		t.Fatalf("%+v %v", rep, err)
	}
	fails.Store(-100)
	bDone.Store(false)
	rep, err = s.Run(tasks)
	if err == nil || rep.Skipped != 2 {
		t.Fatalf("expected give-up with c skipped: %+v %v", rep, err)
	}
}

func TestPermanentErrorsAreNotRetried(t *testing.T) {
	bad := errors.New("bad input")
	s := Scheduler{Workers: 1, MaxAttempts: 5, Permanent: func(err error) bool { return errors.Is(err, bad) }}
	rep, err := s.Run([]Task{{Name: "x", Run: func() error { return bad }}})
	if !errors.Is(err, bad) || rep.Attempts != 1 {
		t.Fatal(rep, err)
	}
}

func TestCycleDetected(t *testing.T) {
	if _, err := (Scheduler{Workers: 1, MaxAttempts: 1}).Run([]Task{{Name: "x", Deps: []string{"x"}}}); err == nil {
		t.Fatal("cycle not detected")
	}
}
