package main

import (
	"errors"
	"sync"
	"testing"
)

func TestNoConnectionSharedByTwoCallers(t *testing.T) {
	p := NewConnPool(2)
	var mu sync.Mutex
	inUse := map[int]bool{}
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			c, _ := p.Get()
			mu.Lock()
			if inUse[c.ID] {
				t.Error("shared connection")
			}
			inUse[c.ID] = true
			mu.Unlock()
			mu.Lock()
			inUse[c.ID] = false
			mu.Unlock()
			p.Put(c)
		})
	}
	wg.Wait()
}

func TestShutdownWakesWaitersAndRejectsDoublePut(t *testing.T) {
	p := NewConnPool(1)
	c, _ := p.Get()
	done := make(chan error)
	go func() { _, err := p.Get(); done <- err }()
	p.Shutdown()
	if err := <-done; !errors.Is(err, ErrShutdown) {
		t.Fatal(err)
	}
	if p.Put(c) != nil || !errors.Is(p.Put(c), ErrNotOwned) {
		t.Fatal("double put")
	}
}
