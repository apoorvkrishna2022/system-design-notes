package main

import (
	"errors"
	"fmt"
)

// Mediator is all a component knows about the rest of the system.
type Mediator interface {
	Notify(event Event, o *Order)
}

type Event string

const (
	Placed       Event = "placed"
	Reserved     Event = "reserved"
	OutOfStock   Event = "out-of-stock"
	Charged      Event = "charged"
	ChargeFailed Event = "charge-failed"
)

type Order struct {
	ID     string
	Qty    int
	Card   string
	Status string
}

var errDeclined = errors.New("card declined")

// The components below never call each other. They do their job and report.
type Inventory struct {
	Stock int
	m     Mediator
}

func (i *Inventory) Reserve(o *Order) {
	if o.Qty > i.Stock {
		i.m.Notify(OutOfStock, o)
		return
	}
	i.Stock -= o.Qty
	i.m.Notify(Reserved, o)
}
func (i *Inventory) Release(o *Order) { i.Stock += o.Qty }

type Payments struct{ m Mediator }

func (p *Payments) Charge(o *Order) {
	if o.Card == "expired" {
		p.m.Notify(ChargeFailed, o)
		return
	}
	p.m.Notify(Charged, o)
}

type Shipping struct{ Shipped []string }

func (s *Shipping) Ship(o *Order) { s.Shipped = append(s.Shipped, o.ID) }

type Mail struct{ Sent []string }

func (m *Mail) Send(o *Order, text string) {
	m.Sent = append(m.Sent, fmt.Sprintf("%s: %s", o.ID, text))
}
