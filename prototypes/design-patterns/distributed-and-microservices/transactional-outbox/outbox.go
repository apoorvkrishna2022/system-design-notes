package main

import "errors"

type Broker struct {
	Down      bool
	Delivered []string
}

func (b *Broker) Publish(id string) error {
	if b.Down {
		return errors.New("broker unreachable")
	}
	b.Delivered = append(b.Delivered, id)
	return nil
}

// PlaceOrderDualWrite is the broken version: two systems, no shared transaction.
func PlaceOrderDualWrite(r Repository, b *Broker, id string) error {
	if err := r.Atomically(func(tx Tx) error { tx.SaveOrder(Order{id}); return nil }); err != nil {
		return err
	}
	return b.Publish("OrderPlaced:" + id) // if this fails, the event is lost
}

// PlaceOrder writes the order and the event in ONE transaction.
func PlaceOrder(r Repository, id string) error {
	return r.Atomically(func(tx Tx) error {
		tx.SaveOrder(Order{id})
		tx.AddToOutbox(Message{ID: "OrderPlaced:" + id, Payload: id})
		return nil
	})
}

var ErrCrash = errors.New("relay crashed")

// Relay polls the outbox and publishes. It publishes BEFORE marking, so a crash
// in between causes a duplicate, never a loss: at-least-once delivery.
func Relay(r Repository, b *Broker, crashBeforeMark bool) error {
	for _, m := range r.Unsent() {
		if err := b.Publish(m.ID); err != nil {
			return err // stays unsent; next poll retries, order preserved
		}
		if crashBeforeMark {
			return ErrCrash
		}
		r.MarkSent(m.ID)
	}
	return nil
}
