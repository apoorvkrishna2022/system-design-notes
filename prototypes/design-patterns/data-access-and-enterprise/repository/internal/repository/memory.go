package repository

import (
	"slices"
	"strings"
	"sync"
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
)

// Memory is the test double and the simplest implementation. It stores and
// returns copies, so a caller cannot change stored data without calling Save.
type Memory struct {
	mu   sync.RWMutex
	rows map[string]domain.Subscription
}

func NewMemory() *Memory { return &Memory{rows: map[string]domain.Subscription{}} }

func (m *Memory) Get(id string) (domain.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.rows[id]
	if !ok {
		return s, domain.ErrNotFound
	}
	return s, nil
}

func (m *Memory) Save(s domain.Subscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[s.ID] = s
	return nil
}

func (m *Memory) DueBy(now time.Time) ([]domain.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var due []domain.Subscription
	for _, s := range m.rows {
		if s.Due(now) {
			due = append(due, s)
		}
	}
	slices.SortFunc(due, func(a, b domain.Subscription) int { return strings.Compare(a.ID, b.ID) })
	return due, nil
}
