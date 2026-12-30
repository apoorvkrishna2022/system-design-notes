package main

import "sync"

// RWLock allows many readers OR one writer, built from a mutex and a condition
// variable. It prefers writers: once a writer is waiting, new readers queue,
// otherwise a steady stream of readers would starve the writer forever.
type RWLock struct {
	mu             sync.Mutex
	cond           *sync.Cond
	readers        int
	writing        bool
	waitingWriters int
}

func NewRWLock() *RWLock {
	l := &RWLock{}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *RWLock) RLock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for l.writing || l.waitingWriters > 0 {
		l.cond.Wait()
	}
	l.readers++
}

func (l *RWLock) RUnlock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.readers == 0 {
		panic("RUnlock of unlocked RWLock")
	}
	l.readers--
	if l.readers == 0 {
		l.cond.Broadcast()
	}
}

func (l *RWLock) Lock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.waitingWriters++
	for l.writing || l.readers > 0 {
		l.cond.Wait()
	}
	l.waitingWriters--
	l.writing = true
}

func (l *RWLock) Unlock() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.writing {
		panic("Unlock of unlocked RWLock")
	}
	l.writing = false
	l.cond.Broadcast()
}
