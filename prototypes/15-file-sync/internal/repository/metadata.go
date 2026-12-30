// Package repository holds one interface per aggregate and its implementations.
package repository

import (
	"slices"
	"sync"

	"prototypes/15-file-sync/internal/domain"
)

// MetadataRepository stands for the sharded relational metadata database. The
// chapter picks a relational one because commits must be atomic.
type MetadataRepository interface {
	// Append adds a version only if base is still the latest number, else
	// domain.ErrConflict. This compare-and-set makes "first writer wins".
	Append(ref domain.Ref, base int, v domain.Version) (domain.Version, error)
	Versions(ref domain.Ref) []domain.Version // oldest first
	Refs() []domain.Ref
	Grant(ref domain.Ref, user string, write bool) error
	Access(ref domain.Ref, user string) (read, write bool)
	Watchers(ref domain.Ref) []string // owner and everyone it is shared with
	// ChangesSince returns journal entries visible to user after cursor, and
	// the new cursor. The journal doubles as the offline backup queue: an
	// offline device just asks from where it stopped.
	ChangesSince(user string, cursor int) ([]domain.Change, int)
	Prune(ref domain.Ref, keep int) // drop all but the newest keep versions
}

type Memory struct {
	mu      sync.RWMutex
	files   map[domain.Ref][]domain.Version
	grants  map[domain.Ref]map[string]bool // user -> may write
	journal []domain.Change
}

func NewMemory() *Memory {
	return &Memory{files: map[domain.Ref][]domain.Version{}, grants: map[domain.Ref]map[string]bool{}}
}

func latest(vs []domain.Version) int {
	if len(vs) == 0 {
		return 0
	}
	return vs[len(vs)-1].Number
}

func (m *Memory) Append(ref domain.Ref, base int, v domain.Version) (domain.Version, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if latest(m.files[ref]) != base {
		return v, domain.ErrConflict
	}
	v.Number = base + 1
	v.Blocks = slices.Clone(v.Blocks)
	m.files[ref] = append(m.files[ref], v)
	m.journal = append(m.journal, domain.Change{Seq: len(m.journal) + 1, Ref: ref, Version: v.Number, Device: v.Device})
	return v, nil
}

func (m *Memory) Versions(ref domain.Ref) []domain.Version {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.files[ref])
}

func (m *Memory) Refs() (out []domain.Ref) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for r := range m.files {
		out = append(out, r)
	}
	return out
}

func (m *Memory) Grant(ref domain.Ref, user string, write bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.files[ref]) == 0 {
		return domain.ErrNotFound
	}
	if m.grants[ref] == nil {
		m.grants[ref] = map[string]bool{}
	}
	m.grants[ref][user] = write
	// Journal it, so the new reader's devices learn about the file.
	m.journal = append(m.journal, domain.Change{Seq: len(m.journal) + 1, Ref: ref, Version: latest(m.files[ref])})
	return nil
}

func (m *Memory) Access(ref domain.Ref, user string) (read, write bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.access(ref, user)
}

func (m *Memory) access(ref domain.Ref, user string) (bool, bool) {
	if ref.Owner == user {
		return true, true
	}
	write, ok := m.grants[ref][user]
	return ok, write
}

func (m *Memory) Watchers(ref domain.Ref) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []string{ref.Owner}
	for u := range m.grants[ref] {
		out = append(out, u)
	}
	return out
}

func (m *Memory) ChangesSince(user string, cursor int) ([]domain.Change, int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.Change
	for _, c := range m.journal[min(max(cursor, 0), len(m.journal)):] {
		if ok, _ := m.access(c.Ref, user); ok {
			out = append(out, c)
		}
	}
	return out, len(m.journal)
}

func (m *Memory) Prune(ref domain.Ref, keep int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if vs := m.files[ref]; len(vs) > keep && keep > 0 {
		m.files[ref] = slices.Clone(vs[len(vs)-keep:])
	}
}
