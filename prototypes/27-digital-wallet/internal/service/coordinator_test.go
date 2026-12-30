package service_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"prototypes/27-digital-wallet/internal/demo"
	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/service"
)

var protocols = []domain.Protocol{domain.TwoPC, domain.TCC, domain.Saga}

func TestCrashRecoveryConservesMoney(t *testing.T) {
	for _, p := range protocols {
		for _, at := range []string{service.AfterPhase1, service.AfterDecision} {
			for _, to := range []string{"bob", "nobody"} {
				c, co := demo.NewWallets(0)
				co.CrashAt = at
				_ = co.Transfer("x", p, domain.Move("alice", to, 10_00))
				co.Recover()
				a, _ := c.Balance("alice")
				b, _ := c.Balance("bob")
				moved := a == 90_00 && b == 110_00
				untouched := a == 100_00 && b == 100_00
				if c.Total() != 500_00 || !(moved || untouched) || (to == "nobody" && !untouched) {
					t.Errorf("%s crash %s to %s: alice %d bob %d", p, at, to, a, b)
				}
				if err := co.Transfer("x", p, domain.Move("alice", to, 10_00)); (err == nil) != moved {
					t.Errorf("%s %s: retry disagrees with balances: %v", p, at, err)
				}
			}
		}
	}
}

func TestIdempotentAndValidated(t *testing.T) {
	for _, p := range protocols {
		c, co := demo.NewWallets(0)
		for range 3 {
			if err := co.Transfer("x", p, domain.Move("alice", "bob", 100)); err != nil {
				t.Fatal(err)
			}
		}
		if a, _ := c.Balance("alice"); a != 99_00 {
			t.Fatal(p, a)
		}
		if err := co.Transfer("x", p, domain.Move("alice", "bob", 200)); !errors.Is(err, domain.ErrReused) {
			t.Fatal(err)
		}
		if err := co.Transfer("y", p, domain.Move("alice", "bob", 1000_00)); err == nil {
			t.Fatal("overdraft accepted")
		}
		if err := co.Transfer("z", p, []domain.Leg{{Account: "alice", Delta: -1}, {Account: "bob", Delta: 2}}); err == nil {
			t.Fatal("unbalanced accepted")
		}
	}
}

func TestConcurrentTransfersNeverCreateMoney(t *testing.T) {
	names := []string{"alice", "bob", "carol", "dave", "erin"}
	for _, p := range protocols {
		c, co := demo.NewWallets(0)
		var wg sync.WaitGroup
		for i := range 200 {
			wg.Go(func() {
				_ = co.Transfer(fmt.Sprint(i), p, domain.Move(names[i%5], names[(i+2)%5], 30_00))
			})
		}
		wg.Wait()
		if c.Total() != 500_00 {
			t.Fatal(p, c.Total())
		}
		for _, n := range names {
			if v, _ := c.Balance(n); v < 0 {
				t.Fatal(p, n, v)
			}
		}
	}
}
