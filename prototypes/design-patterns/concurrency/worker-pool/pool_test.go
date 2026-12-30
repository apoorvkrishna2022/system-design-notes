package main

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestBoundedAndDrains(t *testing.T) {
	p := NewPool(4, 100)
	var now, peak, done atomic.Int64
	for range 100 {
		if err := p.Submit(func() error {
			n := now.Add(1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			now.Add(-1)
			done.Add(1)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	p.Close()
	if done.Load() != 100 || peak.Load() > 4 {
		t.Fatalf("done=%d peak=%d", done.Load(), peak.Load())
	}
	if err := p.Submit(func() error { return nil }); !errors.Is(err, ErrPoolClosed) {
		t.Fatalf("submit after close: %v", err)
	}
}

func TestPanicIsContainedAndFullQueueRejects(t *testing.T) {
	p := NewPool(1, 1)
	block, started := make(chan struct{}), make(chan struct{})
	p.Submit(func() error { close(started); <-block; panic("boom") })
	<-started
	p.Submit(func() error { return nil })
	if err := p.Submit(func() error { return nil }); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("want queue full, got %v", err)
	}
	close(block)
	if errs := p.Close(); len(errs) != 1 {
		t.Fatalf("errors: %v", errs)
	}
}
