package main

// Event is a fact that already happened.
type Event struct{ Type, OrderID string }

// Bus stands in for Kafka/RabbitMQ. Delivery is queued, not recursive, so
// events are handled in publish order.
type Bus struct {
	subs  map[string][]func(Event)
	queue []Event
	Trace []string
}

func NewBus() *Bus { return &Bus{subs: map[string][]func(Event){}} }

func (b *Bus) Subscribe(typ string, f func(Event)) { b.subs[typ] = append(b.subs[typ], f) }
func (b *Bus) Publish(e Event)                     { b.queue = append(b.queue, e) }

// Drain delivers until nothing is left. Single goroutine: deterministic.
func (b *Bus) Drain() {
	for len(b.queue) > 0 {
		e := b.queue[0]
		b.queue = b.queue[1:]
		b.Trace = append(b.Trace, e.Type)
		for _, f := range b.subs[e.Type] {
			f(e)
		}
	}
}
