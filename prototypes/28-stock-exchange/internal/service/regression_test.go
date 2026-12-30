package service_test

import (
	"strings"
	"testing"
	"time"

	"prototypes/28-stock-exchange/internal/demo"
	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/service"
)

// Cancelling yesterday's order must not give back any of today's volume limit.
func TestCancelDoesNotRefundAnotherDaysVolume(t *testing.T) {
	c := service.NewCore(repository.NewMemoryAccounts(), repository.NewLinkedBook)
	c.Fund("u", 1_000_000, "ACME", 0)
	c.DailyLimit = 10
	var seq uint64
	apply := func(day int, typ domain.CommandType, qty int64, target uint64) domain.Event {
		seq++
		ev, err := c.Apply(domain.Command{Seq: seq, Time: int64(day) * int64(24*time.Hour), Type: typ,
			User: "u", Symbol: "ACME", Side: domain.Buy, Price: 100, Qty: qty, OrderID: target})
		if err != nil {
			t.Fatal(err)
		}
		return ev[0]
	}
	old := apply(1, domain.NewOrder, 10, 0)
	apply(2, domain.NewOrder, 10, 0)
	apply(2, domain.CancelOrder, 0, old.OrderID)
	if got := apply(2, domain.NewOrder, 10, 0); got.Reason != domain.ErrRisk.Error() {
		t.Fatalf("limit of 10 per day bypassed: %+v", got)
	}
}

// The log stores names in fixed NUL-padded fields, so a name containing NUL
// would replay as a different user.
func TestNULNamesRejected(t *testing.T) {
	for _, c := range []domain.Command{
		{Type: domain.NewOrder, User: "ana\x00", Symbol: "ACME", Side: domain.Buy, Price: 1, Qty: 1},
		{Type: domain.NewOrder, User: "ana", Symbol: "AC" + strings.Repeat("\x00", 1), Side: domain.Buy, Price: 1, Qty: 1},
	} {
		if c.Validate() == nil {
			t.Errorf("accepted %q %q", c.User, c.Symbol)
		}
	}
}

// Looking up an unknown wallet must not make a replica differ from the others.
func TestReadingAnAccountDoesNotChangeTheHash(t *testing.T) {
	c := demo.NewCore(repository.NewLinkedBook)
	before := c.Hash()
	c.Account("nobody")
	if c.Hash() != before {
		t.Fatal("a read changed the state fingerprint")
	}
}
