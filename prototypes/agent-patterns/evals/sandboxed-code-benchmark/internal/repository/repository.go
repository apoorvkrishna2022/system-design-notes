// Package repository stores tasks and agent workspaces.
package repository

import (
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/domain"
)

// Limits on what an agent may put in a workspace.
const (
	maxFiles    = 8
	maxFileSize = 4096
)

// Workspace is the only "file system" the agent can touch. In production this is
// a throw-away container or microVM file system.
type Workspace interface {
	Read(path string) (string, error)
	Write(path, content string) error
	Files() []string
}

// Sandboxes creates workspaces from a task's starting files.
type Sandboxes interface {
	Open(files map[string]string) Workspace
}

type memWorkspace struct{ files map[string]string }

func (w *memWorkspace) Read(path string) (string, error) {
	c, ok := w.files[path]
	if !ok {
		return "", domain.ErrNotFound
	}
	return c, nil
}

// Write accepts flat file names only, so "../x" and "/etc/passwd" are refused
// even though nothing here ever reaches a real disk.
func (w *memWorkspace) Write(path, content string) error {
	if path == "" || strings.ContainsAny(path, "/\\") || strings.HasPrefix(path, ".") {
		return domain.ErrBadPath
	}
	if len(content) > maxFileSize {
		return domain.ErrTooLarge
	}
	if _, ok := w.files[path]; !ok && len(w.files) >= maxFiles {
		return domain.ErrTooMany
	}
	w.files[path] = content
	return nil
}

func (w *memWorkspace) Files() []string {
	out := make([]string, 0, len(w.files))
	for name := range w.files {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func copyFiles(files map[string]string) *memWorkspace {
	w := &memWorkspace{files: map[string]string{}}
	for k, v := range files {
		w.files[k] = v
	}
	return w
}

// Fresh gives every trial its own copy of the starting files.
type Fresh struct{}

// Open implements Sandboxes.
func (Fresh) Open(files map[string]string) Workspace { return copyFiles(files) }

// Reused is the bad design: one workspace survives across trials, so whatever an
// earlier trial wrote is still there for the next one.
type Reused struct{ ws *memWorkspace }

// Open implements Sandboxes.
func (r *Reused) Open(files map[string]string) Workspace {
	if r.ws == nil {
		r.ws = copyFiles(files)
	}
	return r.ws
}

// Tasks is the benchmark's task set.
type Tasks interface {
	All() []domain.Task
}
