package service_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"prototypes/26-payment-system/internal/demo"
	"prototypes/26-payment-system/internal/domain"
	"prototypes/26-payment-system/internal/psp"
	"prototypes/26-payment-system/internal/repository"
	"prototypes/26-payment-system/internal/signature"
)

func newWorld(t *testing.T) *demo.World {
	t.Helper()
	w, err := demo.NewWorld(filepath.Join(t.TempDir(), "j"), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Ledger.Close() })
	return w
}

func TestDoubleClick(t *testing.T) {
	if n := demo.DoubleClick(repository.NewCheckThenAct(demo.Barrier(50)), 50); n != 50 {
		t.Fatal("expected the race, got", n)
	}
	if n := demo.DoubleClick(repository.NewMemoryIdempotency(), 50); n != 1 {
		t.Fatal(n)
	}
}

func TestExactlyOnceUnderFaults(t *testing.T) {
	w := newWorld(t)
	w.PSP.Inject("p1", psp.FaultUnavailable, psp.FaultTimeoutAfterWork)
	w.PSP.Inject("p2", psp.FaultWebhookTwice)
	body := demo.Payment("c", "card_ok", "p1:a:10.00", "p2:b:20.00")
	for range 3 { // client retries
		if code, _ := w.Service.Create("k", body); code != 202 {
			t.Fatal(code)
		}
	}
	w.Sim.Drain()
	if w.PSP.ChargeCount() != 2 || len(w.Ledger.All()) != 2 {
		t.Fatal(w.PSP.ChargeCount(), len(w.Ledger.All()))
	}
	b := w.Wallet.Balances()
	if b["a"] != 971 || b["b"] != 1942 || !w.Service.Done("c") {
		t.Fatal(b)
	}
	if m, err := w.Service.Reconcile(w.PSP.Settlement()); err != nil || len(m) != 0 {
		t.Fatal("clean run must reconcile", m, err)
	}
}

func TestPayoutCannotOverdraw(t *testing.T) {
	w := newWorld(t)
	w.Service.Create("k", demo.Payment("c", "card_ok", "p:a:10.00"))
	w.Sim.Drain()
	if err := w.Service.Payout("w", "a", 10_000); !errors.Is(err, domain.ErrInsufficient) {
		t.Fatal(err)
	}
	for range 2 {
		if err := w.Service.Payout("w2", "a", 500); err != nil {
			t.Fatal(err)
		}
	}
	if w.Wallet.Balances()["a"] != 471 {
		t.Fatal(w.Wallet.Balances())
	}
}

func TestReconcileRepairsAndReports(t *testing.T) {
	w := newWorld(t)
	f := psp.FaultBlackhole
	w.PSP.Inject("p", f, f, f, f, f)
	w.Service.Create("k", demo.Payment("c", "card_ok", "p:a:10.00"))
	w.Sim.Drain()
	if len(w.Ledger.All()) != 0 {
		t.Fatal("should not be booked yet")
	}
	m, err := w.Service.Reconcile(w.PSP.Settlement() + "ch_x,ghost,100\n")
	if err != nil || len(m) != 2 || m[0].Class != domain.Unknown || m[1].Class != domain.AutoFixable {
		t.Fatal(m, err)
	}
	if len(w.Ledger.All()) != 1 || w.Wallet.Balances()["a"] != 971 {
		t.Fatal("replay did not book the payment")
	}
}

// Reconciliation must not fast-forward the scheduler: a 3-D Secure payment that
// is waiting for the buyer stays pending, and the clock does not jump.
func TestReconcileDoesNotFastForwardTime(t *testing.T) {
	w := newWorld(t)
	w.Service.Create("k", demo.Payment("c", "card_3ds", "p:a:10.00"))
	w.Sim.RunUntil(time.Second)
	if _, err := w.Service.Reconcile(w.PSP.Settlement()); err != nil {
		t.Fatal(err)
	}
	if o, _ := w.Service.Orders.Get("p"); o.Status != domain.Executing || w.Sim.Now() != time.Second {
		t.Fatal(o.Status, w.Sim.Now())
	}
}

// A settled order never changes, even if the provider later says otherwise.
func TestFinalStatusNeverChanges(t *testing.T) {
	w := newWorld(t)
	w.Service.Create("k", demo.Payment("c", "card_ok", "p:a:10.00"))
	w.Sim.Drain()
	body := []byte(`{"id":"late","payment_order_id":"p","status":"failed"}`)
	if err := w.Service.Webhook(signature.Sign(w.Secret, body, w.Sim.Now()), body); err != nil {
		t.Fatal(err)
	}
	if o, _ := w.Service.Orders.Get("p"); o.Status != domain.Success {
		t.Fatal(o.Status)
	}
}

// The broker delivers at least once, so the books must absorb a redelivery.
func TestRedeliveredSuccessBooksOnce(t *testing.T) {
	w := newWorld(t)
	w.Service.Create("k", demo.Payment("c", "card_ok", "p:a:10.00"))
	w.Sim.Drain()
	w.Broker.Publish("payment.succeeded", "p")
	w.Sim.Drain()
	if len(w.Ledger.All()) != 1 || w.Wallet.Balances()["a"] != 971 || len(w.Broker.DLQ) != 0 {
		t.Fatal(w.Ledger.All(), w.Wallet.Balances(), w.Broker.DLQ)
	}
}

func TestLedgerRejectsUnbalanced(t *testing.T) {
	w := newWorld(t)
	err := w.Ledger.Append(domain.Txn{ID: "x", Entries: []domain.Entry{{Account: "a", Amount: 2}, {Account: "b", Amount: -1}}})
	if !errors.Is(err, domain.ErrUnbalanced) || len(w.Ledger.All()) != 0 {
		t.Fatal(err)
	}
}
