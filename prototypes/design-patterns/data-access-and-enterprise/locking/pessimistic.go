package main

import (
	"context"
	"sync"
	"time"
)

type lease struct {
	owner   string
	token   uint64
	expires time.Time
}

// LockManager grants exclusive, expiring locks (SELECT ... FOR UPDATE, or a
// lock service). The expiry stops a dead holder from blocking everyone; the
// increasing token lets storage reject a holder that was only paused.
type LockManager struct {
	mu     sync.Mutex
	leases map[string]lease
	next   uint64
	now    func() time.Time
}

func NewLockManager(now func() time.Time) *LockManager {
	return &LockManager{leases: map[string]lease{}, now: now}
}

func (m *LockManager) TryAcquire(key, owner string, ttl time.Duration) (token uint64, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l, held := m.leases[key]; held && m.now().Before(l.expires) {
		return 0, false
	}
	m.next++
	m.leases[key] = lease{owner, m.next, m.now().Add(ttl)}
	return m.next, true
}

// Acquire polls with a growing, capped delay until ctx gives up.
func (m *LockManager) Acquire(ctx context.Context, key, owner string, ttl time.Duration) (uint64, error) {
	for wait := 50 * time.Microsecond; ; wait = min(wait*2, 5*time.Millisecond) {
		if t, ok := m.TryAcquire(key, owner, ttl); ok {
			return t, nil
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(wait):
		}
	}
}

// Release only releases the caller's own grant.
func (m *LockManager) Release(key string, token uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.leases[key].token == token {
		delete(m.leases, key)
	}
}

// WriteFenced books only if no newer lock holder has touched the row and the
// seat is free.
func (s *Seats) WriteFenced(id, holder string, token uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.rows[id]
	if token < r.Fence {
		return ErrStale
	}
	r.Fence = token
	defer func() { s.rows[id] = r }() // remember the fence even when taken
	if r.Holder != "" {
		return ErrTaken
	}
	r.Holder, r.Version = holder, r.Version+1
	return nil
}

func BookPessimistic(ctx context.Context, m *LockManager, s *Seats, id, user string) error {
	token, err := m.Acquire(ctx, id, user, time.Second)
	if err != nil {
		return err
	}
	defer m.Release(id, token)
	if s.Read(id).Holder != "" {
		return ErrTaken
	}
	return s.WriteFenced(id, user, token)
}
