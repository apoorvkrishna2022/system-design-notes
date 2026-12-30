package main

import (
	"errors"
	"time"
)

var (
	ErrEmpty    = errors.New("order has no lines")
	ErrPaid     = errors.New("order is already paid")
	ErrNotFound = errors.New("order not found")
)

// Order is a rich domain object. It has no column names, no tags and no
// database handle: it can be designed around behaviour alone.
type Order struct {
	ID     string
	Lines  []Line
	PaidAt time.Time // zero means unpaid
}

type Line struct {
	SKU        string
	Qty        int
	PriceCents int
}

func (o *Order) Total() (sum int) {
	for _, l := range o.Lines {
		sum += l.Qty * l.PriceCents
	}
	return sum
}

func (o *Order) Pay(at time.Time) error {
	switch {
	case len(o.Lines) == 0:
		return ErrEmpty
	case !o.PaidAt.IsZero():
		return ErrPaid
	}
	o.PaidAt = at
	return nil
}
