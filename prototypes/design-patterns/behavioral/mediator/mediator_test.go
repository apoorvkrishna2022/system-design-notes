package main

import (
	"slices"
	"testing"
)

func TestWorkflows(t *testing.T) {
	cases := []struct {
		card   string
		qty    int
		status string
		stock  int
		ships  int
	}{
		{"visa", 2, "paid", 3, 1},
		{"expired", 2, "payment-failed", 5, 0},
		{"visa", 6, "rejected", 5, 0},
	}
	for _, tc := range cases {
		c := NewCheckout(5)
		o := &Order{ID: "x", Qty: tc.qty, Card: tc.card}
		c.Place(o)
		if o.Status != tc.status || c.Inventory.Stock != tc.stock || len(c.Shipping.Shipped) != tc.ships || len(c.Mail.Sent) != 1 {
			t.Errorf("%+v: status=%s stock=%d", tc, o.Status, c.Inventory.Stock)
		}
	}
}

func TestFailureFlow(t *testing.T) {
	c := NewCheckout(1)
	c.Place(&Order{Qty: 1, Card: "expired"})
	if !slices.Equal(c.Trace, []Event{Placed, Reserved, ChargeFailed}) {
		t.Fatal(c.Trace)
	}
}
