package main

import "sync"

type Priority int

const (
	Background Priority = iota // analytics, prefetch
	Normal                     // browsing
	Critical                   // checkout
)

// Shedder rejects work at the door once too much is already admitted. Lower
// priorities are cut off earlier, leaving headroom for critical requests.
type Shedder struct {
	mu       sync.Mutex
	inFlight int
	limits   [3]int
}

// NewShedder: background may use half of capacity, normal 80%, critical all.
func NewShedder(capacity int) *Shedder {
	return &Shedder{limits: [3]int{capacity / 2, capacity * 8 / 10, capacity}}
}

// Admit returns a release function, or ok=false if the request must be shed
// (an HTTP handler would answer 503 with Retry-After).
func (s *Shedder) Admit(p Priority) (release func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inFlight >= s.limits[p] {
		return nil, false
	}
	s.inFlight++
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.inFlight--
	}), true
}
