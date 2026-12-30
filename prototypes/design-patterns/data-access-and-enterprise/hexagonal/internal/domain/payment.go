// Package domain is the centre of the hexagon. It imports nothing of ours.
package domain

import "errors"

var (
	ErrInvalid  = errors.New("amount and key are required")
	ErrDeclined = errors.New("payment declined")
	ErrNotFound = errors.New("payment not found")
	ErrMismatch = errors.New("idempotency key reused with a different amount")
)

type Payment struct {
	Key   string // idempotency key chosen by the client
	Cents int64
	Ref   string // processor reference
}
