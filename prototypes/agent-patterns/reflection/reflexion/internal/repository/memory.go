// Package repository is the agent's episodic memory: short lessons written
// after failed trials, kept per task, newest last, in a bounded window.
package repository

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"sync"
)

type Episodes interface {
	Add(task, lesson string) error
	Lessons(task string) ([]string, error)
}

// File persists to one JSON file (production: a database table or KV store), so
// lessons survive a restart. One process at a time; no cross-process locking.
type File struct {
	path   string
	window int
	mu     sync.Mutex
}

const maxLesson = 200

func NewFile(path string, window int) *File { return &File{path: path, window: window} }

func (f *File) load() (map[string][]string, error) {
	all := map[string][]string{}
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return all, nil
	}
	if err != nil {
		return nil, err
	}
	return all, json.Unmarshal(b, &all)
}

func (f *File) Lessons(task string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all, err := f.load()
	return all[task], err
}

func (f *File) Add(task, lesson string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	all, err := f.load()
	if err != nil {
		return err
	}
	if r := []rune(lesson); len(r) > maxLesson {
		lesson = string(r[:maxLesson]) // one rambling reply must not flood the prompt
	}
	list := append(all[task], lesson)
	all[task] = list[max(0, len(list)-f.window):] // oldest lessons fall out
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	tmp := f.path + ".tmp" // write then rename: never a half-written memory
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}
