package repository

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
)

// Golden is the growing set of human-labelled examples.
type Golden interface {
	Append(r domain.Record) error
	All() ([]domain.Record, error)
}

// FileGolden keeps one JSON object per line, appended and synced. Human labels
// are expensive, so they are the one thing here worth making durable.
type FileGolden struct {
	mu   sync.Mutex
	path string
}

// NewFileGolden uses the file at path, creating it on first append.
func NewFileGolden(path string) *FileGolden { return &FileGolden{path: path} }

// Append implements Golden.
func (g *FileGolden) Append(r domain.Record) (err error) {
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	f, err := os.OpenFile(g.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if _, err = f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// All implements Golden. A last line with no newline is a write cut off by a
// crash and is ignored; damage anywhere else is reported.
func (g *FileGolden) All() ([]domain.Record, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	data, err := os.ReadFile(g.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(data, []byte("\n"))
	var out []domain.Record
	for i, line := range lines[:len(lines)-1] {
		var r domain.Record
		if err := json.Unmarshal(line, &r); err != nil {
			return nil, fmt.Errorf("golden file line %d: %w", i+1, err)
		}
		out = append(out, r)
	}
	return out, nil
}
