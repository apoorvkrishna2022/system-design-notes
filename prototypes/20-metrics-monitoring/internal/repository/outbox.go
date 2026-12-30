package repository

import (
	"encoding/json"
	"os"
	"slices"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
)

// FileOutbox keeps notifications in a JSON file (a key-value store such as
// Cassandra in the chapter). Writing a temp file and renaming it is atomic.
type FileOutbox struct{ Path string }

func (f FileOutbox) Load() (out []domain.Notification, err error) {
	b, err := os.ReadFile(f.Path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &out)
	}
	return out, err
}

func (f FileOutbox) Save(ns []domain.Notification) error {
	b, err := json.Marshal(ns)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.Path+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(f.Path+".tmp", f.Path)
}

// MemoryTargets is an in-process service discovery registry.
type MemoryTargets struct {
	mu      sync.Mutex
	targets []domain.Target
}

func (m *MemoryTargets) Register(t domain.Target) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.targets = append(m.targets, t)
}

func (m *MemoryTargets) List() []domain.Target {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.targets)
}
