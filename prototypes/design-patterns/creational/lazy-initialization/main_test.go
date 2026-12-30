package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestOnePerKey(t *testing.T) {
	var opens atomic.Int32
	m := NewMultiton(slowOpen(&opens))
	got := make([]*Client, 100)
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() { got[i], _ = m.Get([]string{"a", "b"}[i%2]) })
	}
	wg.Wait()
	for i, c := range got {
		if c != got[i%2] {
			t.Fatal("different instances for one key")
		}
	}
	if opens.Load() != 2 {
		t.Fatal(opens.Load())
	}
}

func TestErrorsAreNotCached(t *testing.T) {
	var opens atomic.Int32
	m := NewMultiton(slowOpen(&opens))
	if _, err := m.Get("flaky"); err == nil {
		t.Fatal("want error")
	}
	if c, err := m.Get("flaky"); err != nil || c == nil {
		t.Fatal(err)
	}
}

// A panicking open must not leave the key stuck for every later caller.
func TestPanicDoesNotWedgeKey(t *testing.T) {
	first := true
	m := NewMultiton(func(k string) (*Client, error) {
		if first {
			first = false
			panic("boom")
		}
		return &Client{k}, nil
	})
	func() {
		defer func() { recover() }()
		m.Get("a")
	}()
	done := make(chan error, 1)
	go func() { _, err := m.Get("a"); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("key is wedged")
	}
}
