// Package pubsub is the in-process stand-in for Redis pub/sub, which chat
// servers use to reach users connected to OTHER servers.
//
// It is deliberately "fire and forget": a message nobody is listening for, or
// that a slow subscriber has no room for, is dropped. So it must only carry
// hints ("you have new mail", "Ann is online"), never the only copy of data.
package pubsub

import "sync"

// Bus routes values to the subscribers of a topic.
type Bus[T any] struct {
	mu     sync.RWMutex
	topics map[string]map[chan T]bool
}

// New returns an empty bus.
func New[T any]() *Bus[T] { return &Bus[T]{topics: map[string]map[chan T]bool{}} }

// Subscribe delivers future publications on topic to ch.
func (b *Bus[T]) Subscribe(topic string, ch chan T) (cancel func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.topics[topic] == nil {
		b.topics[topic] = map[chan T]bool{}
	}
	b.topics[topic][ch] = true
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.topics[topic], ch)
		if len(b.topics[topic]) == 0 {
			delete(b.topics, topic)
		}
	}
}

// Publish never blocks. It returns how many subscribers the topic has.
func (b *Bus[T]) Publish(topic string, v T) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.topics[topic] {
		select {
		case ch <- v:
		default:
		}
	}
	return len(b.topics[topic])
}
