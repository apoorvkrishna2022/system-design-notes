package main

import (
	"crypto/sha256"
	"errors"
	"sync"
	"time"
)

var (
	ErrInProgress = errors.New("409: a request with this key is still running")
	ErrMismatch   = errors.New("422: key reused with different parameters")
)

type record struct {
	fingerprint [32]byte
	done        bool
	response    string
	expires     time.Time
}

// Store remembers what each key produced. In production it is a database table
// with a UNIQUE constraint on the key, written in the same transaction as the
// side effect, so that a crash cannot separate the two.
type Store struct {
	mu   sync.Mutex
	recs map[string]*record
	ttl  time.Duration
}

func NewStore(ttl time.Duration) *Store { return &Store{recs: map[string]*record{}, ttl: ttl} }

// Do runs op at most once per key and replays its response afterwards.
// An op error means "nothing happened": the key is released for a retry.
func (s *Store) Do(key, payload string, op func() (string, error)) (resp string, replayed bool, err error) {
	fp := sha256.Sum256([]byte(payload))

	// Step 1: claim the key atomically. Check-then-insert without the lock
	// would let two concurrent duplicates both pass.
	s.mu.Lock()
	r := s.recs[key]
	if r != nil && r.done && time.Now().After(r.expires) {
		r = nil
	}
	if r != nil {
		defer s.mu.Unlock()
		switch {
		case r.fingerprint != fp:
			return "", false, ErrMismatch
		case !r.done:
			return "", false, ErrInProgress
		}
		return r.response, true, nil
	}
	r = &record{fingerprint: fp}
	s.recs[key] = r
	s.mu.Unlock()

	// Step 2: run without the lock; step 3: record or release.
	completed := false
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if completed && err == nil {
			r.done, r.response, r.expires = true, resp, time.Now().Add(s.ttl)
		} else {
			delete(s.recs, key)
		}
	}()
	resp, err = op()
	completed = true // stays false if op panics
	return resp, false, err
}
