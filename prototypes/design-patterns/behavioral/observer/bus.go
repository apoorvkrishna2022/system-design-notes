package main

import "sync"

// OrderPlaced is the event the subject publishes.
type OrderPlaced struct {
	ID    string
	Cents int
}

// Bus is the subject. Each observer gets its own buffered queue and goroutine,
// so a slow one delays only itself. Delivery is at most once and in memory.
type Bus struct {
	mu     sync.Mutex
	subs   map[*Subscription]bool
	closed bool
}

type Subscription struct {
	bus     *Bus
	queue   chan OrderPlaced
	done    chan struct{}
	dropped int // guarded by bus.mu
}

func NewBus() *Bus { return &Bus{subs: map[*Subscription]bool{}} }

// Subscribe registers a callback with room for buffer pending events.
func (b *Bus) Subscribe(buffer int, handle func(OrderPlaced)) *Subscription {
	s := &Subscription{bus: b, queue: make(chan OrderPlaced, buffer), done: make(chan struct{})}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		close(s.queue)
	} else {
		b.subs[s] = true
	}
	go func() {
		defer close(s.done)
		for e := range s.queue {
			handle(e)
		}
	}()
	return s
}

// Publish never blocks. A full queue drops the event and counts it: a policy
// every async observer must choose (block, drop, or persist).
func (b *Bus) Publish(e OrderPlaced) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for s := range b.subs {
		select {
		case s.queue <- e:
		default:
			s.dropped++
		}
	}
}

// remove closes the queue exactly once. The caller holds b.mu, which is why
// Publish can never send on a closed channel.
func (b *Bus) remove(s *Subscription) {
	if b.subs[s] {
		delete(b.subs, s)
		close(s.queue)
	}
}

// Cancel unsubscribes and waits for queued events to finish. Forgetting this
// is the classic observer memory leak. Do not call it from inside the callback.
func (s *Subscription) Cancel() {
	s.bus.mu.Lock()
	s.bus.remove(s)
	s.bus.mu.Unlock()
	<-s.done
}

func (s *Subscription) Dropped() int {
	s.bus.mu.Lock()
	defer s.bus.mu.Unlock()
	return s.dropped
}

// Close drains every subscriber.
func (b *Bus) Close() {
	b.mu.Lock()
	b.closed = true
	var all []*Subscription
	for s := range b.subs {
		all = append(all, s)
		b.remove(s)
	}
	b.mu.Unlock()
	for _, s := range all {
		<-s.done
	}
}
