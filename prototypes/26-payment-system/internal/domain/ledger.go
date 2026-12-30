package domain

import (
	"fmt"
	"strings"
)

// Entry is one leg of a transaction: positive = debit, negative = credit.
type Entry struct {
	Account string `json:"account"`
	Amount  Cents  `json:"amount_cents"`
}

// Txn is a set of entries that must sum to zero. History is append-only: a
// mistake is fixed by posting a reversal, never by editing.
type Txn struct {
	ID      string  `json:"id"` // unique: posting the same ID twice has no effect
	Ref     string  `json:"ref"`
	Kind    string  `json:"kind"`
	Entries []Entry `json:"entries"`
}

// Validate enforces the double-entry rule.
func (t Txn) Validate() error {
	var sum Cents
	for _, e := range t.Entries {
		sum += e.Amount
	}
	if sum != 0 || len(t.Entries) < 2 {
		return fmt.Errorf("%w (txn %s, sum %d)", ErrUnbalanced, t.ID, sum)
	}
	return nil
}

// Reversal is the mirror image of t.
func (t Txn) Reversal() Txn {
	rev := Txn{ID: "reversal:" + t.ID, Ref: t.Ref, Kind: "reversal"}
	for _, e := range t.Entries {
		rev.Entries = append(rev.Entries, Entry{e.Account, -e.Amount})
	}
	return rev
}

// MerchantAccount names a seller's liability account.
func MerchantAccount(seller string) string { return "merchant:" + seller }

// MerchantOf is the inverse of MerchantAccount.
func MerchantOf(account string) (string, bool) { return strings.CutPrefix(account, "merchant:") }
