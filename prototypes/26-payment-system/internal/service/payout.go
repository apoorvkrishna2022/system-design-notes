package service

import (
	"errors"

	"prototypes/26-payment-system/internal/domain"
)

// Payout sends a seller's balance to their bank (stands for a payout provider).
func (p *Payments) Payout(payoutID, seller string, amount domain.Cents) error {
	txnID := "payout:" + payoutID
	want := domain.Entry{Account: domain.MerchantAccount(seller), Amount: amount}
	if t, ok := p.Ledger.Get(txnID); ok {
		if t.Entries[0] != want {
			return domain.ErrKeyReused
		}
		return nil // already paid
	}
	if amount <= 0 {
		return errors.New("payout must be positive")
	}
	// Take the money from the wallet first: refusing here prevents overdraft. If
	// the ledger write then fails, retrying the same payout id completes it.
	if err := p.Wallet.Apply(txnID, seller, -amount); err != nil {
		return err
	}
	return p.Ledger.Append(domain.Txn{ID: txnID, Ref: payoutID, Kind: "payout", Entries: []domain.Entry{
		want, {Account: "platform_bank", Amount: -amount},
	}})
}
