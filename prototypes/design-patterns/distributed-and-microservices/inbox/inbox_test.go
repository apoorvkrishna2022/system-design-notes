package main

import (
	"sync"
	"testing"
)

func TestConcurrentRedeliveryAppliesOnce(t *testing.T) {
	r := NewWalletRepository()
	if _, err := r.ApplyOnce(Message{"1", "a", 5}, true); err == nil || r.Balance("a") != 0 {
		t.Fatal("crash must leave no trace")
	}
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { r.ApplyOnce(Message{"1", "a", 5}, false) })
	}
	wg.Wait()
	r.ApplyOnce(Message{"2", "a", 5}, false)
	if r.Balance("a") != 10 {
		t.Fatal(r.Balance("a"))
	}
}
