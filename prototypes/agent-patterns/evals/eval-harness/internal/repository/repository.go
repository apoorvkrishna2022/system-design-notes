// Package repository stores run records as JSON files. In production: the
// database behind an experiment tracking tool.
package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"

	"prototypes/agent-patterns/evals/eval-harness/internal/domain"
)

// Runs saves and loads run records.
type Runs interface {
	Save(domain.Run) error
	Load(name string) (domain.Run, error)
}

// Files keeps one file per run.
type Files struct{ dir string }

// NewFiles stores under dir.
func NewFiles(dir string) Files { return Files{dir} }

var safeName = regexp.MustCompile(`^[a-z0-9-]+$`)

func (f Files) path(name string) (string, error) {
	if !safeName.MatchString(name) {
		return "", errors.New("run name must be letters, digits or -")
	}
	return filepath.Join(f.dir, name+".json"), nil
}

// Save implements Runs. A run is immutable: saving a name twice fails.
func (f Files) Save(r domain.Run) error {
	p, err := f.path(r.Name)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, werr := file.Write(b)
	return errors.Join(werr, file.Close())
}

// Load implements Runs.
func (f Files) Load(name string) (r domain.Run, err error) {
	p, err := f.path(name)
	if err != nil {
		return r, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}
