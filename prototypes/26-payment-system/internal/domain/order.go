package domain

import (
	"errors"
	"time"
)

// Order statuses: NOT_STARTED -> EXECUTING -> SUCCESS | FAILED.
const (
	NotStarted = "NOT_STARTED"
	Executing  = "EXECUTING"
	Success    = "SUCCESS"
	Failed     = "FAILED"
)

// Order is a row of the payment_orders table.
type Order struct {
	ID            string        `json:"payment_order_id"`
	CheckoutID    string        `json:"checkout_id"`
	Seller        string        `json:"seller_account"`
	Amount        Cents         `json:"amount_cents"`
	Currency      string        `json:"currency"`
	Card          string        `json:"-"`
	Token         string        `json:"psp_token,omitempty"`
	Status        string        `json:"status"`
	LedgerUpdated bool          `json:"ledger_updated"`
	WalletUpdated bool          `json:"wallet_updated"`
	CreatedAt     time.Duration `json:"-"`
}

// Final reports whether the status can no longer change.
func (o Order) Final() bool { return o.Status == Success || o.Status == Failed }

// PaymentRequest is the body of POST /v1/payments: one checkout, many orders.
type PaymentRequest struct {
	CheckoutID string         `json:"checkout_id"`
	CardToken  string         `json:"card_token"` // never a card number: that stays at the PSP
	Orders     []OrderRequest `json:"payment_orders"`
}

// OrderRequest is one seller's share. Amount is a string on purpose.
type OrderRequest struct {
	ID       string `json:"payment_order_id"`
	Seller   string `json:"seller_account"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

// Domain errors.
var (
	ErrDuplicate    = errors.New("already exists")
	ErrNotFound     = errors.New("not found")
	ErrInsufficient = errors.New("insufficient balance")
	ErrUnbalanced   = errors.New("ledger: entries do not sum to zero")
	ErrKeyInFlight  = errors.New("a request with this idempotency key is still running")
	ErrKeyReused    = errors.New("idempotency key reused with a different request")
)
