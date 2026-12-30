// Package domain holds benchmark items and the training text.
package domain

// Item is a benchmark question with a variant: same skill, different numbers.
type Item struct {
	Question, Answer               string
	VariantQuestion, VariantAnswer string
}

// Corpus is the training text, when you have it. Vendors of closed models do
// not give it to you, which is why behavioural probes matter.
type Corpus []string
