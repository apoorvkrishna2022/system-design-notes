package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNoOverdraftUnderConcurrency(t *testing.T) {
	s := NewEventStore()
	s.Append("a", 0, Event{Kind: Deposited, Paise: 100})
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if err := Withdraw(s, "a", 10); err == nil {
				ok.Add(1)
			} else if !errors.Is(err, ErrInsufficient) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	a, _ := Rehydrate(s, "a", Account{})
	if ok.Load() != 10 || a.Balance != 0 || a.Version != 11 {
		t.Fatal(ok.Load(), a)
	}
	if err := s.Append("a", 0, Event{}); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if b, n := Rehydrate(s, "a", a); b != a || n != 0 {
		t.Fatal(b, n)
	}
}
