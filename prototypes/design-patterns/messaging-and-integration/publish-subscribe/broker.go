package main

import (
	"sync"
	"sync/atomic"
)

// Event is a fact that already happened. Publishers do not say who must act on it.
type Event struct {
	Topic   string
	OrderID string
}

// Subscription is one subscriber's private mailbox. Because every subscriber
// has its own buffer and goroutine, a slow one only fills its own mailbox.
type Subscription struct {
	Name    string
	topic   string
	ch      chan Event
	done    chan struct{}
	dropped atomic.Int64
}

// Dropped counts events lost because this subscriber's mailbox was full.
func (s *Subscription) Dropped() int64 { return s.dropped.Load() }

// Broker stands in for Redis Pub/Sub, Google Pub/Sub, SNS or a NATS server.
type Broker struct {
	mu     sync.RWMutex
	subs   map[string][]*Subscription
	closed bool
}

func NewBroker() *Broker { return &Broker{subs: map[string][]*Subscription{}} }

// Subscribe registers a handler. It only receives events published after this call.
func (b *Broker) Subscribe(topic, name string, buffer int, handle func(Event)) *Subscription {
	s := &Subscription{Name: name, topic: topic, ch: make(chan Event, buffer), done: make(chan struct{})}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		close(s.done)
		return s
	}
	b.subs[topic] = append(b.subs[topic], s)
	go func() {
		defer close(s.done)
		for e := range s.ch {
			handle(e)
		}
	}()
	return s
}

// Publish copies the event into every mailbox of the topic and never blocks.
// The policy for a full mailbox here is "drop and count"; the alternatives are
// blocking the publisher (back-pressure) or persisting to disk (Kafka).
func (b *Broker) Publish(e Event) (accepted int) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return 0
	}
	for _, s := range b.subs[e.Topic] {
		select {
		case s.ch <- e:
			accepted++
		default:
			s.dropped.Add(1)
		}
	}
	return accepted
}

// Close stops publishing and waits until each mailbox is drained.
func (b *Broker) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	var all []*Subscription
	for _, list := range b.subs {
		all = append(all, list...)
	}
	for _, s := range all {
		close(s.ch) // safe: Publish cannot be sending while we hold the write lock
	}
	b.mu.Unlock()
	for _, s := range all {
		<-s.done
	}
}
