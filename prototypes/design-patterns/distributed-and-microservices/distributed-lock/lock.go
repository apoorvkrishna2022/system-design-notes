package main

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrHeld  = errors.New("lock is held")
	ErrStale = errors.New("stale fencing token")
)

// LockService grants leases. Every grant returns a number larger than any
// before it: the fencing token.
type LockService struct {
	mu      sync.Mutex
	now     func() time.Time
	token   uint64
	current uint64 // token of the holder
	expires time.Time
}

func (l *LockService) Acquire(ttl time.Duration) (uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.now().Before(l.expires) {
		return 0, ErrHeld
	}
	l.token++
	l.current, l.expires = l.token, l.now().Add(ttl)
	return l.token, nil
}

// Release is a no-op unless the caller still holds the lock, so a late client
// cannot release somebody else's.
func (l *LockService) Release(token uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if token == l.current {
		l.expires = time.Time{}
	}
}

// Storage is the protected resource. The check MUST happen here: a client cannot
// know that its own lease expired between checking and writing.
type Storage struct {
	mu      sync.Mutex
	Value   string
	highest uint64
}

func (s *Storage) WriteUnfenced(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Value = v
}

func (s *Storage) Write(token uint64, v string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token < s.highest {
		return ErrStale
	}
	s.highest, s.Value = token, v
	return nil
}
