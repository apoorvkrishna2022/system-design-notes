package repository

import (
	"sync"

	"prototypes/07-unique-id/internal/domain"
)

// MemoryHighWater is the naive choice: fast, and gone after a restart, so
// every ID is issued again.
type MemoryHighWater struct {
	mu   sync.Mutex
	mark int64
}

// NewMemoryHighWater creates an empty repository.
func NewMemoryHighWater() *MemoryHighWater { return &MemoryHighWater{} }

// Load returns the saved mark.
func (m *MemoryHighWater) Load() (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.mark, nil
}

// Save remembers mark.
func (m *MemoryHighWater) Save(mark int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mark = mark
	return nil
}

// MemoryLeases is a lease table in a map.
type MemoryLeases struct {
	mu     sync.Mutex
	leases map[int]domain.Lease
}

// NewMemoryLeases creates an empty table.
func NewMemoryLeases() *MemoryLeases { return &MemoryLeases{leases: map[int]domain.Lease{}} }

// Get returns the lease for a worker ID.
func (m *MemoryLeases) Get(id int) (domain.Lease, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.leases[id]
	return l, ok
}

// Put stores a lease.
func (m *MemoryLeases) Put(id int, l domain.Lease) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.leases[id] = l
}
