// Package domain holds the shop records the specialists answer from.
package domain

import "errors"

// ErrNotFound means a record does not exist.
var ErrNotFound = errors.New("not found")

// Order is a purchase.
type Order struct {
	ID, Item string
	DaysAgo  int // days since delivery
}

// Policy is a return rule.
type Policy struct {
	Item       string
	WindowDays int
}
