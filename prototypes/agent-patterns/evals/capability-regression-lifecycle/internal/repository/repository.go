// Package repository persists the suite between releases.
package repository

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/domain"
)

// Suites loads and saves task state. Production: a database next to CI.
type Suites interface {
	Load() ([]domain.Task, error)
	Save([]domain.Task) error
}

// Seed is the starting suite.
func Seed() []domain.Task {
	t := func(id, prompt, want string) domain.Task {
		return domain.Task{ID: id, Prompt: prompt, Want: want, Suite: domain.Capability}
	}
	return []domain.Task{
		t("add", "What is 17+25?", "42"),
		t("reverse", "Reverse the word 'stop'.", "pots"),
		t("count", "How many letters in 'banana'?", "6"),
		t("plan", "Order: bake, shop, eat.", "shop,bake,eat"),
		t("broken", "Name the number I am thinking of.", "7"),
	}
}

// Memory keeps the suite in process.
type Memory struct{ tasks []domain.Task }

// NewMemory returns a seeded store.
func NewMemory() *Memory { return &Memory{Seed()} }

// Load returns a copy.
func (m *Memory) Load() ([]domain.Task, error) { return slices.Clone(m.tasks), nil }

// Save replaces the contents.
func (m *Memory) Save(t []domain.Task) error { m.tasks = slices.Clone(t); return nil }

// File stores the suite as JSON so graduation survives between CI runs.
type File struct{ Path string }

// NewFile stores under dir.
func NewFile(dir string) File { return File{filepath.Join(dir, "suite.json")} }

// Load reads the file, or the seed if there is none yet.
func (f File) Load() ([]domain.Task, error) {
	b, err := os.ReadFile(f.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return Seed(), nil
	}
	if err != nil {
		return nil, err
	}
	var t []domain.Task
	return t, json.Unmarshal(b, &t)
}

// Save writes a temp file and renames it, so a crash cannot leave half a suite.
func (f File) Save(t []domain.Task) error {
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.Path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f.Path+".tmp", f.Path)
}
