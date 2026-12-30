package repository

// Idempotency keys make a retried POST return the first answer instead of doing
// the work again. The crucial detail: "look up the key" and "claim the key" must
// be one atomic step (in SQL, an INSERT under a unique constraint). The two
// implementations below differ in exactly that.

import (
	"crypto/sha256"
	"sync"

	"prototypes/26-payment-system/internal/domain"
)

// IdempotencyRepository remembers requests by key.
type IdempotencyRepository interface {
	// Begin claims key. A non-nil replay is the stored response. All zero
	// values mean the caller owns the key and must call Finish.
	Begin(key string, request []byte) (replay []byte, status int, err error)
	Finish(key string, status int, response []byte)
}

type idemRecord struct {
	fingerprint [32]byte
	done        bool
	status      int
	body        []byte
}

// MemoryIdempotency claims atomically (stands for a unique index, or SETNX).
type MemoryIdempotency struct {
	mu   sync.Mutex
	recs map[string]*idemRecord
}

var (
	_ IdempotencyRepository = (*MemoryIdempotency)(nil)
	_ IdempotencyRepository = (*CheckThenAct)(nil)
)

// NewMemoryIdempotency returns an empty store.
func NewMemoryIdempotency() *MemoryIdempotency {
	return &MemoryIdempotency{recs: map[string]*idemRecord{}}
}

// lookup must be called with mu held.
func (s *MemoryIdempotency) lookup(key string, fp [32]byte) (body []byte, status int, found bool, err error) {
	r, ok := s.recs[key]
	switch {
	case !ok:
		return nil, 0, false, nil
	case r.fingerprint != fp:
		return nil, 0, true, domain.ErrKeyReused
	case !r.done:
		return nil, 0, true, domain.ErrKeyInFlight
	}
	return r.body, r.status, true, nil
}

// Begin looks up and claims under one lock.
func (s *MemoryIdempotency) Begin(key string, request []byte) ([]byte, int, error) {
	fp := sha256.Sum256(request)
	s.mu.Lock()
	defer s.mu.Unlock()
	replay, status, found, err := s.lookup(key, fp)
	if !found {
		s.recs[key] = &idemRecord{fingerprint: fp}
	}
	return replay, status, err
}

// Finish stores the response for later replays.
func (s *MemoryIdempotency) Finish(key string, status int, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.recs[key]; r != nil {
		r.done, r.status, r.body = true, status, body
	}
}

// CheckThenAct is the WRONG way, kept to show the race: it looks up, lets go of
// the lock, and only then records the key.
type CheckThenAct struct {
	*MemoryIdempotency
	// Window runs between the check and the write, to make the race repeatable.
	Window func()
}

// NewCheckThenAct returns the racy store.
func NewCheckThenAct(window func()) *CheckThenAct {
	return &CheckThenAct{MemoryIdempotency: NewMemoryIdempotency(), Window: window}
}

// Begin has a gap in which other requests also see "not found".
func (s *CheckThenAct) Begin(key string, request []byte) ([]byte, int, error) {
	fp := sha256.Sum256(request)
	s.mu.Lock()
	replay, status, found, err := s.lookup(key, fp)
	s.mu.Unlock()
	if found {
		return replay, status, err
	}
	s.Window()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recs[key] = &idemRecord{fingerprint: fp}
	return nil, 0, nil
}
