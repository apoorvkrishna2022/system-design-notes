// Package domain holds the entities of a long-context retrieval eval.
package domain

// Needle is a fact planted in filler text.
type Needle struct {
	Key, Value string
	Depth      float64 // 0 = start of the document, 1 = end
}

// Probe is one document plus one question.
type Probe struct {
	Words   int
	Needles []Needle // empty Value means the fact was NOT planted
}
