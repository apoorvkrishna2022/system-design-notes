// Package repository is the agent's environment: a directory it cannot leave.
// In production this is a container or virtual machine.
package repository

import (
	"errors"
	"io/fs"
	"os"
	"slices"
)

// Workspace is everything the agent can touch.
type Workspace interface {
	List() ([]string, error)
	Read(name string) (string, error)
	Write(name, content string) error
	Delete(name string) error
}

const maxFile = 4096

// Dir is a Workspace rooted in a directory. os.Root refuses any path, symlink
// included, that resolves outside it, which string checks on "../" cannot
// promise.
type Dir struct{ root *os.Root }

// Open roots a workspace at dir.
func Open(dir string) (*Dir, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Dir{r}, nil
}

// Close releases the root handle.
func (d *Dir) Close() error { return d.root.Close() }

// List returns the file names at the top level.
func (d *Dir) List() ([]string, error) {
	entries, err := fs.ReadDir(d.root.FS(), ".")
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out, err
}

// Read returns a file of at most maxFile bytes.
func (d *Dir) Read(name string) (string, error) {
	info, err := d.root.Stat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFile {
		return "", errors.New("not a small regular file")
	}
	b, err := d.root.ReadFile(name)
	return string(b), err
}

// Write creates or replaces a file.
func (d *Dir) Write(name, content string) error {
	if len(content) > maxFile {
		return errors.New("content too large")
	}
	return d.root.WriteFile(name, []byte(content), 0o600)
}

// Delete removes a file.
func (d *Dir) Delete(name string) error { return d.root.Remove(name) }
