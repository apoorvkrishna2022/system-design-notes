// Package repository is the skill library. Production systems keep the code in
// a repo or object store and index descriptions in a vector database.
package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"

	"prototypes/agent-patterns/reflection/skill-library/internal/domain"
)

var ErrExists = errors.New("skill already exists")

type Skills interface {
	Save(domain.Skill) error // never overwrites: verified skills stay as verified
	Get(name string) (domain.Skill, bool)
	All() []domain.Skill // in the order learned
}

// File keeps the library in one JSON file so it survives restarts.
type File struct {
	path   string
	mu     sync.Mutex
	skills []domain.Skill
}

func Open(path string) (*File, error) {
	f := &File{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	return f, json.Unmarshal(b, &f.skills)
}

func (f *File) Get(name string) (domain.Skill, bool) {
	for _, s := range f.All() {
		if s.Name == name {
			return s, true
		}
	}
	return domain.Skill{}, false
}

func (f *File) All() []domain.Skill {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]domain.Skill(nil), f.skills...)
}

func (f *File) Save(s domain.Skill) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, old := range f.skills {
		if old.Name == s.Name {
			return fmt.Errorf("%w: %s", ErrExists, s.Name)
		}
	}
	next := append(f.skills[:len(f.skills):len(f.skills)], s)
	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, f.path); err != nil {
		return err
	}
	f.skills = next
	return nil
}
