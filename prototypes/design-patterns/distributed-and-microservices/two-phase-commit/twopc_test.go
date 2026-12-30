package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestAtomicity(t *testing.T) {
	for _, tc := range []struct {
		crash        CrashPoint
		wantA, wantB int
	}{{NoCrash, 90, 110}, {AfterPrepare, 100, 100}, {AfterDecision, 90, 110}} {
		a, b := &Bank{Balance: 100}, &Bank{Balance: 100}
		c := NewCoordinator()
		c.Run("t", tc.crash, Change{a, -10}, Change{b, 10})
		if tc.crash != NoCrash {
			if err := c.Run("u", NoCrash, Change{a, -1}); !errors.Is(err, ErrLocked) {
				t.Fatal("in-doubt row must stay locked", err)
			}
		}
		c.Recover()
		if a.Balance != tc.wantA || b.Balance != tc.wantB || a.InDoubt() || b.InDoubt() {
			t.Fatal(tc.crash, a.Balance, b.Balance)
		}
	}
}

// Run with -race: one coordinator serves many transactions at once.
func TestConcurrentTransactions(t *testing.T) {
	c := NewCoordinator()
	var wg sync.WaitGroup
	banks := make([][2]*Bank, 50)
	for i := range banks {
		banks[i] = [2]*Bank{{Balance: 100}, {Balance: 100}}
		wg.Go(func() {
			if err := c.Run(fmt.Sprint(i), NoCrash, Change{banks[i][0], -10}, Change{banks[i][1], 10}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}
