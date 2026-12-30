// Package repository answers one simple factual follow-up. It stands in for a
// search engine. All people and places are invented.
package repository

import (
	"errors"
	"slices"
	"strings"
)

// ErrNoAnswer means the search found nothing.
var ErrNoAnswer = errors.New("no answer found")

// Search is what the service needs.
type Search interface {
	Lookup(question string) (string, error)
}

// Memory matches a question against entries by required keywords. It is a toy
// ranking: the first key (in sorted order) whose words all appear wins.
type Memory map[string]string

// Lookup finds the first entry whose keywords all occur in the question.
func (m Memory) Lookup(question string) (string, error) {
	q := strings.ToLower(question)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
next:
	for _, k := range keys {
		for _, word := range strings.Fields(k) {
			if !strings.Contains(q, word) {
				continue next
			}
		}
		return m[k], nil
	}
	return "", ErrNoAnswer
}

// Default is the demo data.
func Default() Memory {
	return Memory{
		"ines varga born":  "Ines Varga, designer of the Tallow Bridge, was born in Karsk.",
		"designed tallow":  "The Tallow Bridge was designed by Ines Varga.",
		"karsk river":      "Karsk lies on the river Ode.",
		"born karsk mayor": "The mayor of Karsk is Oto Brandt.",
	}
}
