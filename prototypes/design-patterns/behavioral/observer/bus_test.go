package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestFanOutAndCancel(t *testing.T) {
	b := NewBus()
	var x, y atomic.Int64
	sx := b.Subscribe(10, func(OrderPlaced) { x.Add(1) })
	b.Subscribe(10, func(OrderPlaced) { y.Add(1) })
	b.Publish(OrderPlaced{})
	sx.Cancel()
	sx.Cancel() // idempotent
	b.Publish(OrderPlaced{})
	b.Close()
	if x.Load() != 1 || y.Load() != 2 {
		t.Fatal(x.Load(), y.Load())
	}
	b.Subscribe(1, func(OrderPlaced) { t.Error("closed bus delivered") }).Cancel()
}

func TestSlowSubscriberDropsAreCounted(t *testing.T) {
	b := NewBus()
	release := make(chan struct{})
	var got atomic.Int64
	s := b.Subscribe(1, func(OrderPlaced) { <-release; got.Add(1) })
	for range 10 {
		b.Publish(OrderPlaced{})
	}
	close(release)
	b.Close()
	if int(got.Load())+s.Dropped() != 10 || s.Dropped() < 8 {
		t.Fatal(got.Load(), s.Dropped())
	}
}

func TestConcurrentUse(t *testing.T) {
	b := NewBus()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			s := b.Subscribe(1, func(OrderPlaced) {})
			b.Publish(OrderPlaced{})
			s.Cancel()
		})
	}
	wg.Go(b.Close)
	wg.Wait()
}
