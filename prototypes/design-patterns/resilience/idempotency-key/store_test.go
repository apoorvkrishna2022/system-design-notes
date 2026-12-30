package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestOnceUnderConcurrency(t *testing.T) {
	s := NewStore(time.Hour)
	var runs atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := s.Do("k", "p", func() (string, error) { runs.Add(1); return "ok", nil })
			if err != nil && !errors.Is(err, ErrInProgress) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if runs.Load() != 1 {
		t.Fatalf("ran %d times", runs.Load())
	}
}

func TestReplayMismatchFailureExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStore(time.Hour)
		n := 0
		op := func() (string, error) { n++; return "r", nil }
		if _, _, err := s.Do("k", "p", func() (string, error) { return "", errors.New("declined early") }); err == nil {
			t.Fatal("want error")
		}
		_, _, _ = s.Do("k", "p", op) // failure released the key
		r, replayed, _ := s.Do("k", "p", op)
		if r != "r" || !replayed || n != 1 {
			t.Fatal("no replay")
		}
		if _, _, err := s.Do("k", "other", op); !errors.Is(err, ErrMismatch) {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Hour)
		_, _, _ = s.Do("k", "p", op)
		if n != 2 {
			t.Fatal("expired key should run again")
		}
	})
}

func TestDuplicateWhileRunningIsRejected(t *testing.T) {
	s := NewStore(time.Hour)
	_, _, _ = s.Do("k", "p", func() (string, error) {
		_, _, err := s.Do("k", "p", func() (string, error) { t.Error("duplicate ran"); return "", nil })
		if !errors.Is(err, ErrInProgress) {
			t.Error("want ErrInProgress, got", err)
		}
		return "ok", nil
	})
}
