package service

// Reconciliation is the safety net: compare the provider's settlement file with
// our ledger, and our ledger with our wallet. Retries and idempotency reduce
// mismatches; only reconciliation shows that none are left.

import (
	"encoding/csv"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"prototypes/26-payment-system/internal/domain"
)

// Reconcile compares a settlement CSV with the books and repairs the one case
// that is safe to repair automatically.
func (p *Payments) Reconcile(settlement string) ([]domain.Mismatch, error) {
	rows, err := csv.NewReader(strings.NewReader(settlement)).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []domain.Mismatch
	add := func(class, ref, format string, a ...any) {
		out = append(out, domain.Mismatch{Class: class, Ref: ref, Detail: fmt.Sprintf(format, a...)})
	}
	external := map[string]domain.Cents{}
	for _, r := range rows[min(1, len(rows)):] {
		if len(r) != 3 {
			return nil, fmt.Errorf("settlement row %v: want 3 columns", r)
		}
		n, err := strconv.ParseInt(r[2], 10, 64)
		if err != nil {
			return nil, err
		}
		if _, twice := external[r[1]]; twice {
			add(domain.ManualReview, r[1], "charged twice by PSP (%s is extra): refund", r[0])
			continue
		}
		external[r[1]] = domain.Cents(n)
	}
	internal := map[string]domain.Cents{}
	for _, t := range p.Ledger.All() {
		if t.Kind == "payin" {
			internal[t.Ref] = t.Entries[0].Amount
		}
	}
	for _, ref := range slices.Sorted(maps.Keys(external)) {
		amt := external[ref]
		booked, isBooked := internal[ref]
		o, known := p.Orders.Get(ref)
		switch {
		case !known:
			add(domain.Unknown, ref, "PSP moved %v for an order we never created", amt)
		case amt != o.Amount || (isBooked && booked != amt):
			add(domain.ManualReview, ref, "amount differs: PSP %v, ours %v", amt, o.Amount)
		case !isBooked && o.Status == domain.Failed:
			add(domain.ManualReview, ref, "PSP says succeeded, we say FAILED")
		case !isBooked:
			p.settle(ref, "succeeded")
			if o.Status == domain.Success { // status was right, only the ledger lagged
				p.Broker.Publish("payment.succeeded", ref) // handlers are idempotent
			}
			add(domain.AutoFixable, ref, "PSP charged %v but ledger had no entry: replayed", amt)
		}
	}
	for _, ref := range slices.Sorted(maps.Keys(internal)) {
		if _, ok := external[ref]; !ok {
			add(domain.ManualReview, ref, "ledger has %v, PSP has no charge", internal[ref])
		}
	}
	// Run what is due now (the replays just published). Never fast-forward: that
	// would fire future retries and 3-D Secure completions early.
	p.Sim.RunUntil(p.Sim.Now())

	// Internal check: a seller's ledger liability must equal the wallet balance.
	want := map[string]domain.Cents{}
	for acct, bal := range p.Ledger.Balances() {
		if seller, ok := domain.MerchantOf(acct); ok {
			want[seller] = -bal // liabilities carry credit (negative) balances
		}
	}
	got := p.Wallet.Balances()
	all := maps.Clone(want)
	maps.Copy(all, got)
	for _, seller := range slices.Sorted(maps.Keys(all)) {
		if want[seller] != got[seller] {
			add(domain.ManualReview, domain.MerchantAccount(seller), "wallet %v but ledger says %v", got[seller], want[seller])
		}
	}
	return out, nil
}
