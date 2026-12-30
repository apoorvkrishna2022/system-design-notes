package main

import (
	"errors"
	"sync"
	"testing"

	"prototypes/design-patterns/structural/facade/internal/checkout"
	"prototypes/design-patterns/structural/facade/internal/subsystems"
)

func TestFailuresLeaveNoTrace(t *testing.T) {
	inv := subsystems.NewInventory(map[string]int{"a": 3})
	pay := subsystems.NewPayments()
	svc := checkout.New(inv, pay, subsystems.Shipping{})
	ok := checkout.Order{SKU: "a", Qty: 1, UnitPrice: 10, Card: "c", Address: "x"}
	for _, c := range []struct {
		edit func(*checkout.Order)
		want error
	}{
		{func(o *checkout.Order) { o.Qty = 9 }, subsystems.ErrNoStock},
		{func(o *checkout.Order) { o.Card = "bad-card" }, subsystems.ErrDeclined},
		{func(o *checkout.Order) { o.Address = "nowhere" }, subsystems.ErrNoRoute},
	} {
		o := ok
		c.edit(&o)
		if _, err := svc.PlaceOrder(o); !errors.Is(err, c.want) {
			t.Fatalf("got %v want %v", err, c.want)
		}
		if inv.Left("a") != 3 || pay.Total() != 0 {
			t.Fatalf("%v left stock=%d money=%d", c.want, inv.Left("a"), pay.Total())
		}
	}
}

func TestNoOversellUnderConcurrency(t *testing.T) {
	inv := subsystems.NewInventory(map[string]int{"a": 10})
	pay := subsystems.NewPayments()
	svc := checkout.New(inv, pay, subsystems.Shipping{})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			svc.PlaceOrder(checkout.Order{SKU: "a", Qty: 1, UnitPrice: 10, Card: "c", Address: "x"})
		})
	}
	wg.Wait()
	if inv.Left("a") != 0 || pay.Total() != 100 {
		t.Fatalf("stock=%d money=%d", inv.Left("a"), pay.Total())
	}
}
