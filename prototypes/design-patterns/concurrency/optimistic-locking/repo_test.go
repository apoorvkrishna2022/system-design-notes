package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNeverLosesUpdatesOrOverdraws(t *testing.T) {
	r := &AccountRepo{row: Account{Cents: 1000}}
	var ok atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			// Each conflict means someone else succeeded, so 101 attempts suffice.
			_, err := Withdraw(r, 100, 101, func() {})
			switch {
			case err == nil:
				ok.Add(1)
			case !errors.Is(err, ErrInsufficient):
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ok.Load() != 10 || r.Load().Cents != 0 {
		t.Fatalf("ok=%d balance=%d", ok.Load(), r.Load().Cents)
	}
}

func TestStaleWriteRejected(t *testing.T) {
	r := &AccountRepo{row: Account{Cents: 5}}
	a, b := r.Load(), r.Load()
	if r.Save(a) != nil || !errors.Is(r.Save(b), ErrConflict) {
		t.Fatal("stale write must conflict")
	}
}
