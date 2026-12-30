// Package domain holds the support desk's vocabulary.
package domain

import "errors"

// Route is one specialised path.
type Route string

const (
	Refund    Route = "refund"
	Technical Route = "technical"
	General   Route = "general"
	// Human is the safe fallback when the classifier cannot be trusted.
	Human Route = "human"
)

// Order is something a customer bought.
type Order struct {
	ID       string
	Customer string
	Cents    int
	Refunded bool
}

var (
	ErrNotYours = errors.New("no such order for this customer")
	ErrRefunded = errors.New("order already refunded")
)
