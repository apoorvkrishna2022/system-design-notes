package repository

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"sync"
)

// Memory is what survives between conversations.
type Memory interface {
	Save(user, note string) error
	Notes(user string) ([]string, error)
}

// maxNotes keeps memory, and so every later prompt, from growing without bound.
const maxNotes = 20

// FileMemory stores notes in one JSON file. A database in production.
type FileMemory struct {
	mu   sync.Mutex
	path string
}

// NewFileMemory stores at path.
func NewFileMemory(path string) *FileMemory { return &FileMemory{path: path} }

func (m *FileMemory) load() (map[string][]string, error) {
	all := map[string][]string{}
	b, err := os.ReadFile(m.path)
	if errors.Is(err, fs.ErrNotExist) {
		return all, nil
	}
	if err != nil {
		return nil, err
	}
	return all, json.Unmarshal(b, &all)
}

// Save appends a note.
func (m *FileMemory) Save(user, note string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.load()
	if err != nil {
		return err
	}
	notes := append(all[user], note)
	all[user] = notes[max(0, len(notes)-maxNotes):]
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	// Write then rename, so a crash never leaves a half-written file.
	if err := os.WriteFile(m.path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(m.path+".tmp", m.path)
}

// Notes returns one user's notes.
func (m *FileMemory) Notes(user string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all, err := m.load()
	return slices.Clone(all[user]), err
}
