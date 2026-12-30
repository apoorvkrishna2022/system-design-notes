package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestEverySubscriberGetsEveryEvent(t *testing.T) {
	b := NewBroker()
	var a, c, other atomic.Int64
	b.Subscribe("t", "a", 100, func(Event) { a.Add(1) })
	b.Subscribe("t", "c", 100, func(Event) { c.Add(1) })
	b.Subscribe("x", "other", 100, func(Event) { other.Add(1) })
	for range 50 {
		b.Publish(Event{Topic: "t"})
	}
	b.Close()
	if a.Load() != 50 || c.Load() != 50 || other.Load() != 0 {
		t.Fatalf("a=%d c=%d other=%d", a.Load(), c.Load(), other.Load())
	}
}

func TestSlowSubscriberDoesNotBlockPublisher(t *testing.T) {
	b := NewBroker()
	release := make(chan struct{})
	s := b.Subscribe("t", "stuck", 1, func(Event) { <-release })
	accepted := 0
	for range 10 {
		accepted += b.Publish(Event{Topic: "t"}) // would deadlock if it blocked
	}
	if int64(accepted)+s.Dropped() != 10 || s.Dropped() < 8 {
		t.Fatalf("accepted=%d dropped=%d", accepted, s.Dropped())
	}
	close(release)
	b.Close()
}

func TestConcurrentPublishAndClose(t *testing.T) {
	b := NewBroker()
	b.Subscribe("t", "a", 4, func(Event) {})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				b.Publish(Event{Topic: "t"})
			}
		})
	}
	b.Close()
	wg.Wait()
	if b.Publish(Event{Topic: "t"}) != 0 {
		t.Fatal("publish after close must be a no-op")
	}
}
