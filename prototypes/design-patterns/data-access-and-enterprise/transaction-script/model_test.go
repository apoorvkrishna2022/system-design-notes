package main

import (
	"errors"
	"testing"
)

func TestInvariant(t *testing.T) {
	a := NewAccount(100, 50)
	for _, op := range []func(int64) error{a.Withdraw, a.ChargeFee} {
		if err := op(151); !errors.Is(err, ErrFunds) {
			t.Fatal(err)
		}
		if err := op(-5); !errors.Is(err, ErrAmount) {
			t.Fatal(err)
		}
	}
	if err := a.Withdraw(150); err != nil || a.Balance() != -50 {
		t.Fatal(err, a.Balance())
	}
	a.Freeze()
	if err := a.Withdraw(1); !errors.Is(err, ErrFrozen) {
		t.Fatal(err)
	}
}
