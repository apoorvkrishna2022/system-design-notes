package repository

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sync"
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
)

// File keeps the same rows durable in a JSON file. It reuses Memory for the
// queries and only adds loading and atomic saving. In production this would be
// a SQL implementation; the service would not change.
type File struct {
	mu   sync.Mutex // serialises writers
	path string
	mem  *Memory
}

func OpenFile(path string) (*File, error) {
	f := &File{path: path, mem: NewMemory()}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	return f, json.Unmarshal(b, &f.mem.rows)
}

func (f *File) Get(id string) (domain.Subscription, error)         { return f.mem.Get(id) }
func (f *File) DueBy(now time.Time) ([]domain.Subscription, error) { return f.mem.DueBy(now) }

// Save writes a temp file and renames it over the old one, so a crash leaves
// either the old file or the new one, never half of each.
func (f *File) Save(s domain.Subscription) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mem.mu.RLock()
	next := make(map[string]domain.Subscription, len(f.mem.rows)+1)
	for k, v := range f.mem.rows {
		next[k] = v
	}
	f.mem.mu.RUnlock()
	next[s.ID] = s
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.path+".tmp", b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(f.path+".tmp", f.path); err != nil {
		return err
	}
	return f.mem.Save(s) // memory changes only after disk did
}
