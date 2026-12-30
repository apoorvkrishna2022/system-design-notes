package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// Every (state, operation) pair is checked; anything absent must be rejected.
func TestTransitionTable(t *testing.T) {
	legal := map[string]string{
		"created/confirm": "authorized", "created/cancel": "canceled",
		"authorized/capture": "captured", "authorized/cancel": "canceled",
		"captured/refund": "refunded",
	}
	ops := map[string]func(*Payment) error{
		"confirm": (*Payment).Confirm, "capture": (*Payment).Capture,
		"cancel": (*Payment).Cancel, "refund": (*Payment).Refund,
	}
	for _, s := range []state{stCreated, stAuthorized, stCaptured, stCanceled, stRefunded} {
		for name, op := range ops {
			p := &Payment{st: s, Amount: 1}
			err := op(p)
			got, _ := p.Status()
			want, ok := legal[s.name()+"/"+name]
			if !ok {
				want = s.name()
			}
			if ok != (err == nil) || got != want {
				t.Errorf("%s/%s: got %s err=%v", s.name(), name, got, err)
			}
		}
	}
}

func TestSingleCapture(t *testing.T) {
	p := NewPayment(5)
	_ = p.Confirm()
	var n atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if p.Capture() == nil {
				n.Add(1)
			}
		})
	}
	wg.Wait()
	if _, moved := p.Status(); n.Load() != 1 || moved != 5 {
		t.Fatal(n.Load(), moved)
	}
}
