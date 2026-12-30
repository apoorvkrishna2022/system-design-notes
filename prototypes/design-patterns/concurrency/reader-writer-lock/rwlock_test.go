package main

import (
	"sync"
	"testing"
	"time"
)

func TestExclusionUnderLoad(t *testing.T) {
	l := NewRWLock()
	a, b := 0, 0 // writers keep a == b; the race detector also checks this
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				l.Lock()
				a++
				b++
				l.Unlock()
			}
		})
		wg.Go(func() {
			for range 200 {
				l.RLock()
				if a != b {
					t.Error("reader saw half a write")
				}
				l.RUnlock()
			}
		})
	}
	wg.Wait()
	if a != 1600 {
		t.Fatal(a)
	}
}

func TestReadersShareAndWaitingWriterBlocksNewReaders(t *testing.T) {
	l := NewRWLock()
	l.RLock()
	l.RLock() // two readers at once (same goroutine only because no writer waits)
	wrote := make(chan struct{})
	go func() { l.Lock(); close(wrote); l.Unlock() }()
	for {
		l.mu.Lock()
		w := l.waitingWriters
		l.mu.Unlock()
		if w == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	read := make(chan struct{})
	go func() { l.RLock(); close(read); l.RUnlock() }()
	select {
	case <-read:
		t.Fatal("new reader jumped the waiting writer")
	case <-time.After(20 * time.Millisecond):
	}
	l.RUnlock()
	l.RUnlock()
	<-wrote
	<-read
}
