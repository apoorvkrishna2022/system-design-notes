// Package domain describes gas-law principles and questions about them.
package domain

import (
	"math"
	"slices"
)

// Principle says how pressure depends on the other variables, and what it
// assumes stays fixed. The assumptions are what make a principle applicable.
type Principle struct {
	Name     string
	Relation string
	Powers   map[string]int // pressure is proportional to the product var^power
	Holds    []string       // variables that must not change
}

// Question changes some variables by a factor and asks how pressure changes.
type Question struct {
	Text    string
	Changes map[string]float64 // variable -> new/old
}

// AppliesTo returns the first assumption the question breaks, or "".
func (p Principle) AppliesTo(q Question) string {
	for _, v := range p.Holds {
		if f, ok := q.Changes[v]; ok && f != 1 {
			return v
		}
	}
	return ""
}

// Factor computes new pressure / old pressure from the principle.
func (p Principle) Factor(q Question) float64 {
	out := 1.0
	vars := make([]string, 0, len(q.Changes))
	for v := range q.Changes {
		vars = append(vars, v)
	}
	slices.Sort(vars)
	for _, v := range vars {
		out *= math.Pow(q.Changes[v], float64(p.Powers[v]))
	}
	return out
}
