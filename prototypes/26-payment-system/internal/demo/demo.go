package demo

import (
	"fmt"
	"io"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/26-payment-system/internal/domain"
	"prototypes/26-payment-system/internal/psp"
	"prototypes/26-payment-system/internal/repository"
	"prototypes/26-payment-system/internal/signature"
)

// Payment builds a request body; each order is "id:seller:amount".
func Payment(checkout, card string, orders ...string) []byte {
	var parts []string
	for _, o := range orders {
		f := strings.Split(o, ":")
		parts = append(parts, fmt.Sprintf(`{"payment_order_id":%q,"seller_account":%q,"amount":%q,"currency":"USD"}`, f[0], f[1], f[2]))
	}
	return fmt.Appendf(nil, `{"checkout_id":%q,"card_token":%q,"payment_orders":[%s]}`, checkout, card, strings.Join(parts, ","))
}

// DoubleClick fires n concurrent requests with one key at a store and counts how
// many are told "you are the first, go charge the card".
func DoubleClick(store repository.IdempotencyRepository, n int) int {
	var charges atomic.Int32
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if replay, _, err := store.Begin("k", []byte("body")); replay == nil && err == nil {
				charges.Add(1)
				store.Finish("k", 202, []byte("ok"))
			}
		})
	}
	wg.Wait()
	return int(charges.Load())
}

// Barrier returns a function that blocks until n callers have reached it.
func Barrier(n int) func() {
	var wg sync.WaitGroup
	wg.Add(n)
	return func() { wg.Done(); wg.Wait() }
}

// Run narrates every scenario, using dir for the journal files.
func Run(out io.Writer, dir string) error {
	say := func(f string, a ...any) { fmt.Fprintf(out, f+"\n", a...) }
	step := func(title string) { say("\n=== %s ===", title) }
	path := filepath.Join(dir, "ledger.journal")
	w, err := NewWorld(path, say)
	if err != nil {
		return err
	}
	s := w.Service
	pay := func(key string, body []byte) {
		code, resp := s.Create(key, body)
		say("  POST /v1/payments key=%s -> %d %s", key, code, resp)
	}
	order := func(id string) domain.Order { o, _ := s.Orders.Get(id); return o }

	step("1. Money is integers, never floats")
	f := 0.0
	var c domain.Cents
	for range 1000 {
		f += 0.10
		c += 10
	}
	say("  adding $0.10 a thousand times: float64 = %.14f (off by %.2g), int cents = %v", f, math.Abs(f-100), c)

	step("2. Pay-in: one checkout, two sellers")
	pay("k1", Payment("chk1", "card_ok", "po1:alice:19.99", "po2:bob:3.15"))
	w.Sim.Drain()
	say("  payment done: %v", s.Done("chk1"))
	for _, t := range w.Ledger.All() {
		for _, e := range t.Entries {
			side, amt := "debit ", e.Amount
			if amt < 0 {
				side, amt = "credit", -amt
			}
			say("    %-10s %s %-16s %v", t.ID, side, e.Account, amt)
		}
	}

	step("3. The buyer double-clicks Pay")
	say("  20 concurrent requests, check-then-act store: card charged %d times", DoubleClick(repository.NewCheckThenAct(Barrier(20)), 20))
	say("  20 concurrent requests, atomic claim store:   card charged %d time", DoubleClick(repository.NewMemoryIdempotency(), 20))
	pay("k1", Payment("chk1", "card_ok", "po1:alice:19.99", "po2:bob:3.15"))
	pay("k1", Payment("chk1", "card_ok", "po1:alice:999.00"))

	step("4. PSP timeout AFTER charging: retry with the same nonce")
	for _, dedup := range []bool{false, true} {
		t, err := NewWorld(filepath.Join(dir, fmt.Sprintf("x-%v", dedup)), func(string, ...any) {})
		if err != nil {
			return err
		}
		t.PSP.NoDedup = !dedup
		t.PSP.Inject("p", psp.FaultTimeoutAfterWork)
		t.Service.Create("k", Payment("c", "card_ok", "p:alice:50.00"))
		t.Sim.Drain()
		say("  PSP nonce dedup=%-5v -> card charged %d time(s)", dedup, t.PSP.ChargeCount())
		if err := t.Ledger.Close(); err != nil {
			return err
		}
	}
	w.PSP.Inject("po3", psp.FaultUnavailable, psp.FaultTimeoutAfterWork)
	pay("k3", Payment("chk3", "card_ok", "po3:alice:42.00"))
	w.Sim.Drain()

	step("5. Declined card, slow 3-D Secure, duplicated webhook")
	pay("k4", Payment("chk4", "card_declined", "po4:bob:10.00"))
	pay("k5", Payment("chk5", "card_3ds", "po5:carol:75.00"))
	w.Sim.RunUntil(w.Sim.Now() + time.Minute)
	say("  one minute later po5 is %s; the buyer sees 'pending'", order("po5").Status)
	w.Sim.Drain()
	w.PSP.Inject("po6", psp.FaultWebhookTwice)
	pay("k6", Payment("chk6", "card_ok", "po6:bob:8.00"))
	w.Sim.Drain()

	step("6. A forged and a replayed webhook")
	body := []byte(`{"id":"evt_x","payment_order_id":"po4","status":"succeeded"}`)
	say("  wrong secret  -> %v", s.Webhook(signature.Sign([]byte("guess"), body, w.Sim.Now()), body))
	say("  1 hour old    -> %v", s.Webhook(signature.Sign(w.Secret, body, w.Sim.Now()-time.Hour), body))

	step("7. Wallet service outage: ledger proceeds, wallet retries")
	w.Wallet.SetDown(true)
	w.Sim.After(6*time.Second, func() { w.Wallet.SetDown(false); say("    wallet service is back") })
	pay("k7", Payment("chk7", "card_ok", "po7:alice:12.34"))
	w.Sim.Drain()
	say("  po7 ledger_updated=%v wallet_updated=%v", order("po7").LedgerUpdated, order("po7").WalletUpdated)

	step("8. Retries exhausted -> dead-letter queue -> polling job")
	u := psp.FaultUnavailable
	w.PSP.Inject("po8", u, u, u, u, u)
	pay("k8", Payment("chk8", "card_ok", "po8:carol:5.00"))
	w.Sim.Drain()
	say("  stuck EXECUTING: %v (PSP never charged it, so polling cannot settle it: needs a human)", s.PollStuck(time.Second))
	say("  dead letters: %d", len(w.Broker.DLQ))

	step("9. Payout to a seller")
	bal := w.Wallet.Balances()["alice"]
	say("  alice wallet %v", bal)
	say("  overdraw attempt: %v", s.Payout("w1", "alice", bal+1))
	say("  payout $20.00: err=%v", s.Payout("w2", "alice", 2000))
	say("  same payout retried: err=%v, alice wallet %v", s.Payout("w2", "alice", 2000), w.Wallet.Balances()["alice"])

	step("10. Nightly reconciliation with injected mismatches")
	// The provider charges, but every response and the webhook are lost.
	b := psp.FaultBlackhole
	w.PSP.Inject("po9", b, b, b, b, b)
	pay("k9", Payment("chk9", "card_ok", "po9:bob:33.00"))
	w.Sim.Drain()
	say("  PSP charged po9 but our order is still %s", order("po9").Status)
	w.PSP.Corrupt("po2", 100)
	w.PSP.Phantom("ghost", 1234)
	if err := w.Wallet.Apply("bug:1", "carol", 500); err != nil {
		return err
	}
	say("  also injected: po2 settled $1.00 high, a ghost charge, carol's wallet inflated by $5.00")
	found, err := s.Reconcile(w.PSP.Settlement())
	if err != nil {
		return err
	}
	for _, m := range found {
		say("  [%s] %s: %s", m.Class, m.Ref, m.Detail)
	}

	step("11. The books, and recovery from the journal after a crash")
	say("  (positive = debit balance, negative = credit balance)")
	balances := w.Ledger.Balances()
	var sum domain.Cents
	for _, a := range slices.Sorted(maps.Keys(balances)) {
		say("  %-16s %10v", a, balances[a])
		sum += balances[a]
	}
	say("  trial balance (must be zero): %v", sum)
	if err := w.Ledger.Close(); err != nil {
		return err
	}
	again, err := repository.OpenFileLedger(path)
	if err != nil {
		return err
	}
	say("  reopened journal: %d transactions, balances identical: %v", len(again.All()), maps.Equal(again.Balances(), balances))
	return again.Close()
}
