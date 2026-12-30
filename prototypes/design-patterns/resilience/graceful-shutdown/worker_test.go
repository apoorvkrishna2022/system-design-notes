package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var sent, lost atomic.Int64
		s := NewServer()
		load(s, &sent, &lost)
		if err := s.Shutdown(t.Context()); err != nil || sent.Load() != 20 || lost.Load() != 0 {
			t.Fatal(err, sent.Load(), lost.Load())
		}
		if err := s.Submit(func(context.Context) {}); !errors.Is(err, ErrDraining) || s.Ready() {
			t.Fatal("still accepting")
		}

		sent.Store(0)
		s = NewServer()
		load(s, &sent, &lost)
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
		defer cancel()
		if err := s.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
		if sent.Load()+lost.Load() != 20 || lost.Load() == 0 {
			t.Fatal(sent.Load(), lost.Load())
		}
	})
}
