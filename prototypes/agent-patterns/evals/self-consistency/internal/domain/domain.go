// Package domain holds the questions and the vote result.
package domain

// Question is sampled several times. Truth is computed by code where the
// question allows it, and is empty where only a human could know it.
type Question struct {
	ID, Prompt, Truth string
}

// Vote is the agreement among samples.
type Vote struct {
	Answer    string  // most common answer, empty if there was none
	Agreement float64 // share of ALL samples that gave it
	Counts    map[string]int
	Samples   int
}
