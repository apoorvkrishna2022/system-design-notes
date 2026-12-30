package service

import (
	"sync"

	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/repository"
)

// TicketServer is a central counter: in production a small database whose only
// job is auto-increment. Numbers are short and ordered, but every ID costs a
// network round trip and a durable write, and if it is down nobody gets IDs.
type TicketServer struct {
	mu     sync.Mutex
	repo   repository.HighWaterRepository
	next   int64
	step   int64
	down   bool
	writes int
}

// NewTicketServer resumes from the repository. Running two servers with step 2
// and starts 1 and 2 (odds and evens) removes the single point of failure, at
// the cost of strict ordering.
func NewTicketServer(repo repository.HighWaterRepository, start, step int64) (*TicketServer, error) {
	saved, err := repo.Load()
	if err != nil {
		return nil, err
	}
	return &TicketServer{repo: repo, next: max(saved, start), step: step}, nil
}

// SetDown takes the server offline or back.
func (t *TicketServer) SetDown(down bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.down = down
}

// Writes is the number of durable writes performed.
func (t *TicketServer) Writes() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.writes
}

// Reserve claims n consecutive tickets (spaced by step) and returns the first.
// The new high-water mark is saved before the tickets are handed out.
func (t *TicketServer) Reserve(n int64) (int64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.down {
		return 0, domain.ErrServerDown
	}
	first := t.next
	after := first + n*t.step
	if err := t.repo.Save(after); err != nil {
		return 0, err
	}
	t.next = after
	t.writes++
	return first, nil
}

// Segment is the standard optimisation: an app server reserves a block of IDs
// and hands them out from memory. Far fewer round trips and it rides out short
// outages, but a restart loses the unused rest of the block (gaps).
type Segment struct {
	mu          sync.Mutex
	src         *TicketServer
	size        int64
	next, limit int64
}

// NewSegment reserves blocks of size IDs from src.
func NewSegment(src *TicketServer, size int64) *Segment { return &Segment{src: src, size: size} }

// Next returns one ID, refilling the block when it runs out.
func (s *Segment) Next() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next >= s.limit {
		first, err := s.src.Reserve(s.size)
		if err != nil {
			return 0, err
		}
		s.next, s.limit = first, first+s.size*s.src.step
	}
	id := s.next
	s.next += s.src.step
	return id, nil
}
