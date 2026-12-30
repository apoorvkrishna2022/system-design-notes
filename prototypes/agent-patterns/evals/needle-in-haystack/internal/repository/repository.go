// Package repository generates the probe documents.
package repository

import (
	"fmt"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/needle-in-haystack/internal/domain"
)

// Haystacks builds documents and lists the grid to test.
type Haystacks interface {
	Lengths() []int
	Depths() []float64
	Document(p domain.Probe) string
}

// Memory generates deterministic filler in process.
type Memory struct{}

// NewMemory returns the generator.
func NewMemory() Memory { return Memory{} }

// Lengths are document sizes in words (kept small so -live stays cheap).
func (Memory) Lengths() []int { return []int{200, 1000, 4000} }

// Depths are relative needle positions.
func (Memory) Depths() []float64 { return []float64{0, 0.25, 0.5, 0.75, 1} }

var filler = strings.Fields("the harbour was quiet and the clerk filed another routine report about tides weather and cargo while nothing unusual happened")

// Document writes about p.Words words of filler with each needle at its depth.
func (Memory) Document(p domain.Probe) string {
	words := make([]string, p.Words)
	for i := range words {
		words[i] = filler[(i*7+i/13)%len(filler)]
	}
	ns := slices.Clone(p.Needles)
	// Insert from the back so earlier positions are not shifted.
	slices.SortFunc(ns, func(a, b domain.Needle) int {
		if a.Depth > b.Depth {
			return -1
		}
		return 1
	})
	for _, n := range ns {
		if n.Value != "" {
			at := int(n.Depth * float64(p.Words))
			words = slices.Insert(words, at, fmt.Sprintf("NOTE: the %s code is %s.", n.Key, n.Value))
		}
	}
	return strings.Join(words, " ")
}
