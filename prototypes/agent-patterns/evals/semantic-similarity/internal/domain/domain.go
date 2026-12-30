// Package domain holds sentence pairs, questions and metric quality.
package domain

// Pair is two sentences and a human judgement of whether they mean the same.
type Pair struct {
	A, B string
	Same bool
}

// Question is a prompt with a reference answer.
type Question struct {
	ID, Prompt, Reference string
}

// Quality says how well one metric at one threshold agrees with the humans.
type Quality struct {
	Threshold, Accuracy, Precision, Recall float64
}
