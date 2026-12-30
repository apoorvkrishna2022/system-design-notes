// Package repository is the knowledge source the agent's tools read. It stands
// in for a database or a search API. The towns are invented.
package repository

import (
	"errors"
	"slices"
	"strings"
)

// ErrNotFound means the store has no such town.
var ErrNotFound = errors.New("not found")

// Towns is what the tools need.
type Towns interface {
	Population(name string) (int, error)
	Names() []string
}

// Memory is a map-backed Towns.
type Memory map[string]int

// Population looks a town up, ignoring case.
func (m Memory) Population(name string) (int, error) {
	if n, ok := m[strings.ToLower(strings.TrimSpace(name))]; ok {
		return n, nil
	}
	return 0, ErrNotFound
}

// Names lists the towns in a stable order.
func (m Memory) Names() []string {
	var out []string
	for n := range m {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// Default is the demo data.
func Default() Memory { return Memory{"port ellery": 48000, "karsk": 12000, "mill haven": 7500} }
