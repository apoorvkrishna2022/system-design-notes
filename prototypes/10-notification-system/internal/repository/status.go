package repository

import (
	"maps"
	"slices"
	"sync"

	"prototypes/10-notification-system/internal/domain"
)

// StatusRepository answers "what happened to delivery X?" and keeps the
// dead-letter list.
type StatusRepository interface {
	Set(deliveryID string, s domain.Status)
	Get(deliveryID string) (domain.Status, bool)
	// Pending counts unfinished deliveries on the given channels (all if none).
	Pending(chs ...domain.Channel) int
	AddDeadLetter(domain.DeadLetter)
	DeadLetters() []domain.DeadLetter
}

type statusRow struct {
	channel domain.Channel
	status  domain.Status
}

// MemoryStatus is an in-memory StatusRepository.
type MemoryStatus struct {
	mu   sync.Mutex
	rows map[string]statusRow
	dead []domain.DeadLetter
}

// NewMemoryStatus returns an empty store.
func NewMemoryStatus() *MemoryStatus { return &MemoryStatus{rows: map[string]statusRow{}} }

// channelOf reads the middle part of "event/channel/destination".
func channelOf(deliveryID string) domain.Channel {
	_, rest, _ := cut(deliveryID)
	ch, _, _ := cut(rest)
	return domain.Channel(ch)
}

func cut(s string) (string, string, bool) {
	for i := range len(s) {
		if s[i] == '/' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

func (m *MemoryStatus) Set(id string, s domain.Status) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[id] = statusRow{channelOf(id), s}
}

func (m *MemoryStatus) Get(id string) (domain.Status, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rows[id]
	return r.status, ok
}

func (m *MemoryStatus) Pending(chs ...domain.Channel) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for r := range maps.Values(m.rows) {
		if r.status == domain.Pending && (len(chs) == 0 || slices.Contains(chs, r.channel)) {
			n++
		}
	}
	return n
}

func (m *MemoryStatus) AddDeadLetter(d domain.DeadLetter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dead = append(m.dead, d)
}

func (m *MemoryStatus) DeadLetters() []domain.DeadLetter {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.dead)
}
