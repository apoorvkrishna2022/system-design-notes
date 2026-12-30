// Package repository stores the golden set and the accepted baseline run.
package repository

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"prototypes/agent-patterns/evals/golden-regression-gate/internal/domain"
)

// ErrNoBaseline means nothing has been accepted yet.
var ErrNoBaseline = errors.New("no baseline stored")

// Golden is the labelled dataset. Version changes whenever any example does.
type Golden interface {
	All() []domain.Example
	Version() string
}

// Baselines stores the last accepted run.
type Baselines interface {
	Load() (domain.Run, error)
	Save(domain.Run) error
}

// Set is an in-memory Golden.
type Set struct{ ex []domain.Example }

// NewSet copies the examples.
func NewSet(ex ...domain.Example) *Set { return &Set{slices.Clone(ex)} }

// All returns a copy.
func (s *Set) All() []domain.Example { return slices.Clone(s.ex) }

// Version is a content hash, so a baseline can never be silently compared with
// a run on different data.
func (s *Set) Version() string {
	b, _ := json.Marshal(s.ex) // plain structs cannot fail to marshal
	return fmt.Sprintf("%x", sha256.Sum256(b))[:12]
}

// File keeps the baseline as JSON, standing for a file committed next to the
// code or a row in an experiment tracker.
type File struct{ Path string }

// Load reads the baseline.
func (f File) Load() (domain.Run, error) {
	var r domain.Run
	b, err := os.ReadFile(f.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return r, ErrNoBaseline
	}
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

// Save writes to a temp file and renames, so a crash never leaves half a file.
func (f File) Save(r domain.Run) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(f.Path+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f.Path+".tmp", f.Path)
}

// Default is the demo golden set of support tickets.
func Default() *Set {
	e := func(id, text, want string, critical bool) domain.Example {
		return domain.Example{ID: id, Text: text, Want: want, Critical: critical}
	}
	return NewSet(
		e("t1", "I was charged twice this month", "billing", false),
		e("t2", "How do I change my invoice address?", "billing", false),
		e("t3", "The app crashes when I upload a photo", "bug", false),
		e("t4", "Export button does nothing", "bug", false),
		e("t5", "Please add dark mode", "feature", false),
		e("t6", "Would love a weekly email digest", "feature", false),
		e("t7", "Someone else logged into my account", "security", true),
		e("t8", "I got a password reset mail I never asked for", "security", true),
	)
}
