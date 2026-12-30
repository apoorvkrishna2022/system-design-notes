package repository

import (
	"slices"
	"strconv"
	"sync"

	"prototypes/12-chat-system/internal/domain"
)

// MemoryInbox stores a copy per recipient ("fan-out on write"). Cheap to sync,
// but a message to a 100 member group is written 100 times, which is why the
// chapter limits group size.
type MemoryInbox struct {
	mu     sync.RWMutex
	boxes  map[string][]domain.Entry // index = seq-1
	have   map[string]bool
	writes int
}

// NewMemoryInbox returns an empty inbox store.
func NewMemoryInbox() *MemoryInbox {
	return &MemoryInbox{boxes: map[string][]domain.Entry{}, have: map[string]bool{}}
}

func (s *MemoryInbox) Add(user string, m domain.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := user + "\x00" + m.Channel + "\x00" + strconv.FormatUint(m.ID, 10)
	if s.have[key] {
		return
	}
	s.have[key] = true
	s.writes++
	s.boxes[user] = append(s.boxes[user], domain.Entry{Seq: uint64(len(s.boxes[user])) + 1, Message: m})
}

func (s *MemoryInbox) After(user string, seq uint64, n int) []domain.Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	box := s.boxes[user]
	start := int(min(seq, uint64(len(box))))
	return slices.Clone(box[start:min(len(box), start+n)])
}

func (s *MemoryInbox) LastSeq(user string) uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return uint64(len(s.boxes[user]))
}

// Writes is the number of inbox rows written (the write amplification).
func (s *MemoryInbox) Writes() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.writes
}
