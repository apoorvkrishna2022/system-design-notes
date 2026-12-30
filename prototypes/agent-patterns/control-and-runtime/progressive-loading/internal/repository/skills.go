// Package repository serves skills: instructions loaded only when needed.
package repository

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// Meta is the only part of a skill that is always in the prompt.
type Meta struct{ Name, Description string }

// Skills gives the three levels of disclosure.
type Skills interface {
	List() ([]Meta, error)                  // level 1: names and descriptions
	Body(name string) (string, error)       // level 2: the instructions
	File(name, path string) (string, error) // level 3: a referenced file
}

const maxFile = 8 << 10

// Dir reads skills from <root>/<name>/SKILL.md. os.Root refuses any path,
// including through symlinks, that leaves the directory.
type Dir struct{ root *os.Root }

// OpenDir opens a skills folder; call Close when done.
func OpenDir(path string) (*Dir, error) {
	r, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	return &Dir{r}, nil
}

// Close releases the folder.
func (d *Dir) Close() error { return d.root.Close() }

func (d *Dir) read(path string) (string, error) {
	f, err := d.root.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if len(b) > maxFile {
		return "", errors.New("file too large")
	}
	return string(b), err
}

func (d *Dir) skill(name string) (Meta, string, error) {
	if !fs.ValidPath(name) || strings.Contains(name, "/") || name == "." {
		return Meta{}, "", fmt.Errorf("bad skill name %q", name)
	}
	text, err := d.read(name + "/SKILL.md")
	if err != nil {
		return Meta{}, "", fmt.Errorf("no skill %q", name)
	}
	// Front matter: ---\ndescription: ...\n---\nbody
	parts := strings.SplitN(text, "---\n", 3)
	if len(parts) != 3 {
		return Meta{}, "", fmt.Errorf("skill %q has no front matter", name)
	}
	desc, _ := strings.CutPrefix(strings.TrimSpace(parts[1]), "description: ")
	return Meta{name, desc}, parts[2], nil
}

// List implements Skills.
func (d *Dir) List() ([]Meta, error) {
	entries, err := fs.ReadDir(d.root.FS(), ".")
	if err != nil {
		return nil, err
	}
	var out []Meta
	for _, e := range entries {
		if e.IsDir() {
			m, _, err := d.skill(e.Name())
			if err != nil {
				return nil, err
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// Body implements Skills.
func (d *Dir) Body(name string) (string, error) {
	_, body, err := d.skill(name)
	return body, err
}

// File implements Skills. The path must stay inside this skill.
func (d *Dir) File(name, path string) (string, error) {
	if _, _, err := d.skill(name); err != nil {
		return "", err
	}
	if !fs.ValidPath(path) { // rejects "..", absolute and empty paths
		return "", fmt.Errorf("path %q is not allowed", path)
	}
	return d.read(name + "/" + path)
}
