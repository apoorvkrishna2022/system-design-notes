package main

import (
	"errors"
	"testing"
)

func TestOutboxNeverLosesAndNeverInvents(t *testing.T) {
	db, b := NewMemDB(), &Broker{Down: true}
	err := db.Atomically(func(tx Tx) error {
		tx.SaveOrder(Order{"x"})
		tx.AddToOutbox(Message{ID: "x"})
		return errors.New("constraint violation")
	})
	if err == nil || len(db.Unsent()) != 0 || len(db.Orders) != 0 {
		t.Fatal("rollback failed")
	}
	PlaceOrder(db, "1")
	PlaceOrder(db, "2")
	if Relay(db, b, false) == nil || len(db.Unsent()) != 2 {
		t.Fatal("must keep messages while broker down")
	}
	b.Down = false
	Relay(db, b, true)
	Relay(db, b, false)
	if len(b.Delivered) != 3 || b.Delivered[0] != "OrderPlaced:1" || b.Delivered[2] != "OrderPlaced:2" || len(db.Unsent()) != 0 {
		t.Fatal(b.Delivered)
	}
}
