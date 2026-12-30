// Package domain holds the text being compared.
package domain

// Segment is one candidate with its references.
type Segment struct {
	Cand string
	Refs []string
}

// Case is one candidate answer and its human verdict.
type Case struct{ Name, Text, Truth string }
