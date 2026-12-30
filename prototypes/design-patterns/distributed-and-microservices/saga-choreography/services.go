package main

// No service knows the whole flow. Each one reacts to events and emits more.

type Inventory struct{ Stock int }

func (s *Inventory) Register(b *Bus) {
	b.Subscribe("OrderPlaced", func(e Event) {
		if s.Stock == 0 {
			b.Publish(Event{"StockRejected", e.OrderID})
			return
		}
		s.Stock--
		b.Publish(Event{"StockReserved", e.OrderID})
	})
	b.Subscribe("PaymentFailed", func(e Event) { // compensation
		s.Stock++
		b.Publish(Event{"StockReleased", e.OrderID})
	})
}

type Payments struct{ Declined map[string]bool }

func (p *Payments) Register(b *Bus) {
	b.Subscribe("StockReserved", func(e Event) {
		if p.Declined[e.OrderID] {
			b.Publish(Event{"PaymentFailed", e.OrderID})
			return
		}
		b.Publish(Event{"PaymentCaptured", e.OrderID})
	})
}

type Orders struct{ Status map[string]string }

func (o *Orders) Register(b *Bus) {
	end := func(status string) func(Event) {
		return func(e Event) { o.Status[e.OrderID] = status }
	}
	b.Subscribe("PaymentCaptured", end("confirmed"))
	b.Subscribe("StockRejected", end("cancelled: out of stock"))
	b.Subscribe("PaymentFailed", end("cancelled: payment declined"))
}

func (o *Orders) Place(b *Bus, id string) {
	o.Status[id] = "pending"
	b.Publish(Event{"OrderPlaced", id})
}
