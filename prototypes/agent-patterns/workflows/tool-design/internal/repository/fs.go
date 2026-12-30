// Package repository is an in-memory file system with a current directory, the
// detail that makes relative paths dangerous.
package repository

import (
	"errors"
	"maps"
	"path"
)

// ErrNotFound means there is no file at the path.
var ErrNotFound = errors.New("file not found")

// FS is what both tool designs edit.
type FS interface {
	Chdir(dir string)
	Resolve(p string) string
	Read(p string) (string, error)
	Write(p, content string)
}

// Memory implements FS. Not safe for concurrent use: one agent, one FS.
type Memory struct {
	cwd   string
	files map[string]string
}

// NewMemory copies the seed and starts in "/".
func NewMemory(seed map[string]string) *Memory { return &Memory{"/", maps.Clone(seed)} }

// Chdir changes the current directory.
func (m *Memory) Chdir(dir string) { m.cwd = m.Resolve(dir) }

// Resolve makes a path absolute.
func (m *Memory) Resolve(p string) string {
	if !path.IsAbs(p) {
		p = path.Join(m.cwd, p)
	}
	return path.Clean(p)
}

// Read returns a file.
func (m *Memory) Read(p string) (string, error) {
	c, ok := m.files[m.Resolve(p)]
	if !ok {
		return "", ErrNotFound
	}
	return c, nil
}

// Write stores a file.
func (m *Memory) Write(p, content string) { m.files[m.Resolve(p)] = content }
