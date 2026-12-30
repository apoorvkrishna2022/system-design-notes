package repository

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"prototypes/06-kv-store/internal/domain"
)

// MemoryStore keeps everything in maps: fast, simple, and empty after a crash.
type MemoryStore struct{}

// Open returns a new empty repository.
func (MemoryStore) Open(string) (ReplicaRepository, error) {
	return &memory{data: map[string][]domain.Version{}, hints: map[string]domain.Hint{}}, nil
}

// Destroy has nothing to remove.
func (MemoryStore) Destroy(string) error { return nil }

// Durable is false.
func (MemoryStore) Durable() bool { return false }

// Close has nothing to release.
func (MemoryStore) Close() error { return nil }

type memory struct {
	mu    sync.Mutex
	data  map[string][]domain.Version
	hints map[string]domain.Hint // target/key
	seq   uint64
}

func (m *memory) Load(key string) ([]domain.Version, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.data[key]), nil
}

func (m *memory) Merge(key string, vs []domain.Version) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = domain.Reconcile(m.data[key], vs)
	return nil
}

func (m *memory) All() (map[string][]domain.Version, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.data), nil
}

func (m *memory) LoadHint(target, key string) ([]domain.Version, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.hints[target+"/"+key].Versions), nil
}

func (m *memory) MergeHint(target, key string, vs []domain.Version) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := target + "/" + key
	m.hints[id] = domain.Hint{Target: target, Key: key, Versions: domain.Reconcile(m.hints[id].Versions, vs)}
	return nil
}

func (m *memory) Hints() ([]domain.Hint, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := slices.Collect(maps.Values(m.hints))
	slices.SortFunc(out, func(a, b domain.Hint) int { return strings.Compare(a.Target+"/"+a.Key, b.Target+"/"+b.Key) })
	return out, nil
}

func (m *memory) DeleteHint(target, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.hints, target+"/"+key)
	return nil
}

func (m *memory) NextSequence(floor uint64) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq = max(m.seq, floor) + 1
	return m.seq, nil
}

func (m *memory) Close() {}
