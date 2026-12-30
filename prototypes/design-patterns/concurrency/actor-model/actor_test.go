package main

import (
	"errors"
	"sync"
	"testing"
)

func TestSerialisedAndSurvivesCrash(t *testing.T) {
	a := SpawnAccount()
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(func() { a.Deposit(1) })
	}
	wg.Wait()
	if _, err := a.ask(crash, 0); !errors.Is(err, ErrCrashed) {
		t.Fatal(err)
	}
	if b, err := a.Balance(); err != nil || b != 500 {
		t.Fatal(b, err)
	}
	if _, err := a.Withdraw(501); !errors.Is(err, ErrInsufficient) {
		t.Fatal(err)
	}
	a.Stop()
}

func TestStopNeverHangsSenders(t *testing.T) {
	a := SpawnAccount()
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if _, err := a.Deposit(1); err != nil && !errors.Is(err, ErrStopped) {
				t.Error(err)
			}
		})
	}
	a.Stop()
	wg.Wait()
}
