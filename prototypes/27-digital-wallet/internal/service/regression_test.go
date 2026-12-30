package service_test

import (
	"testing"

	"prototypes/27-digital-wallet/internal/demo"
	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/service"
)

// A 2PC participant that voted yes has promised the money. no other transfer
// may spend it in the meantime, or the later commit overdraws the account.
func TestNoProtocolSpendsMoneyPreparedBy2PC(t *testing.T) {
	for _, p := range protocols {
		c, co := demo.NewWallets(0)
		co.CrashAt = service.AfterDecision // committed, not yet applied
		_ = co.Transfer("a", domain.TwoPC, domain.Move("alice", "bob", 80_00))
		co.CrashAt = ""
		if err := co.Transfer("b", p, domain.Move("alice", "carol", 80_00)); err != nil {
			t.Log(p, err) // refused while the row is locked
		}
		co.Recover()
		if a, _ := c.Balance("alice"); a < 0 || c.Total() != 500_00 {
			t.Errorf("%s: alice %d total %d", p, a, c.Total())
		}
	}
}
