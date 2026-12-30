// Package checkout is the facade: one call that drives three subsystems in the
// right order and undoes finished steps when a later one fails.
package checkout

import (
	"fmt"
	"slices"

	"prototypes/design-patterns/structural/facade/internal/subsystems"
)

// Order is all a client needs to know.
type Order struct {
	SKU       string
	Qty       int
	UnitPrice int64
	Card      string
	Address   string
}

type Receipt struct{ PaymentID, Tracking string }

// Service is the facade. It adds no new capability; it hides the choreography.
type Service struct {
	inv  *subsystems.Inventory
	pay  *subsystems.Payments
	ship subsystems.Shipping
}

func New(i *subsystems.Inventory, p *subsystems.Payments, s subsystems.Shipping) *Service {
	return &Service{i, p, s}
}

// PlaceOrder is a small in-process saga. It is NOT atomic: a crash between
// steps would need a durable log to finish the compensation.
func (s *Service) PlaceOrder(o Order) (r Receipt, err error) {
	var undo []func()
	defer func() {
		if err != nil {
			for _, u := range slices.Backward(undo) {
				u()
			}
		}
	}()

	if err = s.inv.Reserve(o.SKU, o.Qty); err != nil {
		return r, fmt.Errorf("reserve: %w", err)
	}
	undo = append(undo, func() { s.inv.Release(o.SKU, o.Qty) })

	id, err := s.pay.Charge(o.Card, o.UnitPrice*int64(o.Qty))
	if err != nil {
		return r, fmt.Errorf("charge: %w", err)
	}
	undo = append(undo, func() { s.pay.Refund(id) })

	trk, err := s.ship.Book(o.Address)
	if err != nil {
		return r, fmt.Errorf("ship: %w", err)
	}
	return Receipt{PaymentID: id, Tracking: trk}, nil
}
