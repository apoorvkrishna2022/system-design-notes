// The state that outlives a context window: a feature list, a progress log and
// the work product, all on disk. os.Root confines every path to one directory.
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// Feature is one requirement. Only the harness sets Passes.
type Feature struct {
	ID     string `json:"id"`
	Want   string `json:"want"`
	File   string `json:"file"`
	Needs  string `json:"needs"` // the file must contain this
	Passes bool   `json:"passes"`
}

// ProgressRepository is everything a new session can learn about old ones.
type ProgressRepository interface {
	Features() ([]Feature, error)
	SaveFeatures([]Feature) error
	Log() (string, error)
	Append(line string) error
	Read(name string) (string, error)
	Write(name, content string) error
}

const (
	featureFile = "features.json"
	logFile     = "progress.txt"
	maxFile     = 4 << 10
)

type fileRepo struct{ root *os.Root }

// replace writes a temp file and renames it, so a crash leaves the old or the
// new content, never half of one.
func (r fileRepo) replace(name string, b []byte) error {
	if err := r.root.WriteFile(name+".tmp", b, 0o600); err != nil {
		return err
	}
	return r.root.Rename(name+".tmp", name)
}

func (r fileRepo) Features() (f []Feature, err error) {
	b, err := r.root.ReadFile(featureFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return f, json.Unmarshal(b, &f)
}

func (r fileRepo) SaveFeatures(f []Feature) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return r.replace(featureFile, b)
}

func (r fileRepo) Log() (string, error) {
	b, err := r.root.ReadFile(logFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(b), err
}

func (r fileRepo) Append(line string) error {
	old, err := r.Log()
	if err != nil {
		return err
	}
	return r.replace(logFile, []byte(old+strings.ReplaceAll(line, "\n", " ")+"\n"))
}

func (r fileRepo) Read(name string) (string, error) {
	b, err := r.root.ReadFile(name)
	return string(b), err
}

// Write is for the model's work files. It may not touch the bookkeeping.
func (r fileRepo) Write(name, content string) error {
	switch {
	case name == featureFile || name == logFile || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".md"):
		return errors.New("only plain .md files may be written")
	case len(content) > maxFile:
		return errors.New("file too large")
	}
	return r.replace(name, []byte(content))
}
