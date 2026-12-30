// Package domain holds entities and domain errors.
package domain

import "errors"

var (
	ErrOverLimit  = errors.New("amount exceeds fraud limit")
	ErrOutOfStock = errors.New("out of stock")
	ErrBadRequest = errors.New("quantity must be positive")
	ErrNoProduct  = errors.New("unknown product")
)

type Order struct {
	Customer, SKU string
	Qty           int
	Cents         int64
}
