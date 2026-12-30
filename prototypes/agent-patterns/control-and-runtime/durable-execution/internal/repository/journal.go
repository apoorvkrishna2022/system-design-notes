// Package repository persists workflow histories. In production this is the
// database of a workflow engine.
package repository

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"sync"

	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/domain"
)

// Journal is an append-only log of one workflow.
type Journal interface {
	Load() ([]domain.Event, error)
	Append(domain.Event) error
}

// Memory is a journal that dies with the process.
type Memory struct {
	mu     sync.Mutex
	events []domain.Event
}

// Load implements Journal.
func (m *Memory) Load() ([]domain.Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.events), nil
}

// Append implements Journal.
func (m *Memory) Append(e domain.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, e)
	return nil
}

// File stores one JSON event per line and fsyncs each append: an event counts
// only once it would survive a power cut.
type File struct{ Path string }

// Load implements Journal. A last line without a newline is a write that was
// interrupted; it never counted, so it is cut off.
func (f File) Load() ([]domain.Event, error) {
	file, err := os.OpenFile(f.Path, os.O_RDWR, 0o600)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	good := bytes.LastIndexByte(data, '\n') + 1
	if good < len(data) {
		if err := file.Truncate(int64(good)); err != nil {
			return nil, err
		}
	}
	var events []domain.Event
	for _, line := range bytes.Split(data[:good], []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var e domain.Event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("corrupt journal: %w", err)
		}
		events = append(events, e)
	}
	return events, nil
}

// Append implements Journal.
func (f File) Append(e domain.Event) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(f.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}
