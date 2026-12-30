// Package repository stores paused runs. The service sees only the interface;
// in production this is a database table.
package repository

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sync"

	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/domain"
)

// Runs is the approval queue.
type Runs interface {
	// Save inserts (Version 0) or updates a run. It fails with
	// domain.ErrConflict unless r.Version matches what is stored.
	Save(r *domain.Run) error
	Get(id string) (domain.Run, error)
}

// Memory keeps runs as encoded bytes, so callers can never share state with
// the store by accident.
type Memory struct {
	mu   sync.Mutex
	rows map[string][]byte
}

// NewMemory is an empty store.
func NewMemory() *Memory { return &Memory{rows: map[string][]byte{}} }

// Save implements Runs.
func (m *Memory) Save(r *domain.Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return save(m.rows, r)
}

// Get implements Runs.
func (m *Memory) Get(id string) (domain.Run, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return get(m.rows, id)
}

func get(rows map[string][]byte, id string) (domain.Run, error) {
	var r domain.Run
	b, ok := rows[id]
	if !ok {
		return r, domain.ErrNotFound
	}
	return r, json.Unmarshal(b, &r)
}

// save is the compare-and-swap that stops two reviewers both winning.
func save(rows map[string][]byte, r *domain.Run) error {
	stored := 0
	if old, err := get(rows, r.ID); err == nil {
		stored = old.Version
	} else if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if stored != r.Version {
		return domain.ErrConflict
	}
	next := *r
	next.Version++
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	rows[r.ID] = b
	r.Version = next.Version
	return nil
}

// File keeps all runs in one JSON file, rewritten atomically, so a paused run
// survives a restart. One process at a time: a database would do the locking.
type File struct {
	mu   sync.Mutex
	path string
}

// NewFile stores runs at path.
func NewFile(path string) *File { return &File{path: path} }

func (f *File) load() (map[string][]byte, error) {
	rows := map[string][]byte{}
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return rows, nil
	}
	if err != nil {
		return nil, err
	}
	return rows, json.Unmarshal(b, &rows)
}

// Save implements Runs: write a temp file, then rename over the old one.
func (f *File) Save(r *domain.Run) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows, err := f.load()
	if err != nil {
		return err
	}
	if err := save(rows, r); err != nil {
		return err
	}
	b, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f.path+".tmp", f.path)
}

// Get implements Runs.
func (f *File) Get(id string) (domain.Run, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows, err := f.load()
	if err != nil {
		return domain.Run{}, err
	}
	return get(rows, id)
}
