// Package domain holds the values the chain-of-thought prototype passes around.
package domain

// Exemplar is a worked example shown to the model before the real question.
// In chain-of-thought prompting the exemplar's reasoning is the whole trick:
// the model imitates its shape.
type Exemplar struct {
	Question string
	Chain    string // the worked steps, ending in "Answer: N"
}

// Result is what one solve produced and how far it can be trusted.
type Result struct {
	Answer   int
	Attempts int
	// Verified means every written step is arithmetically right and the answer
	// is the last step's value. It does NOT mean the steps model the question.
	Verified bool
}
