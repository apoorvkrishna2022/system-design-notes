package main

import (
	"errors"
	"maps"
	"slices"
)

// Config is the originator: a live service configuration.
type Config struct {
	Flags    map[string]string
	Replicas []string
}

// Snapshot is the memento. Its fields are unexported, and Save/Restore are the
// only code that touches them. (In Go the privacy boundary is the package, so
// in a real program put Config and Snapshot in their own package.)
type Snapshot struct {
	flags    map[string]string
	replicas []string
	Note     string // the only thing the caretaker may read
}

// Save copies the maps and slices. Assigning them would only copy a reference.
func (c *Config) Save(note string) Snapshot {
	return Snapshot{maps.Clone(c.Flags), slices.Clone(c.Replicas), note}
}

// Restore copies again, so later edits cannot corrupt the stored snapshot.
func (c *Config) Restore(s Snapshot) {
	c.Flags, c.Replicas = maps.Clone(s.flags), slices.Clone(s.replicas)
}

// History is the caretaker: it keeps mementos but never looks inside.
type History struct {
	max   int
	snaps []Snapshot
}

var ErrNoVersion = errors.New("no such version")

func NewHistory(max int) *History { return &History{max: max} }

// Push keeps at most max snapshots; memory is the price of full copies.
func (h *History) Push(s Snapshot) {
	h.snaps = append(h.snaps, s)
	if len(h.snaps) > h.max {
		h.snaps = slices.Delete(h.snaps, 0, 1)
	}
}

// Back returns the snapshot n steps before the latest (0 = latest).
func (h *History) Back(n int) (Snapshot, error) {
	i := len(h.snaps) - 1 - n
	if n < 0 || i < 0 {
		return Snapshot{}, ErrNoVersion
	}
	return h.snaps[i], nil
}

func (h *History) Notes() (out []string) {
	for _, s := range h.snaps {
		out = append(out, s.Note)
	}
	return out
}
