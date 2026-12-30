// Package domain holds golden examples, run results and the gate decision.
package domain

// Example is one hand-labelled ticket. Critical marks behaviour that must never
// regress, whatever the average does.
type Example struct {
	ID       string
	Text     string
	Want     string // expected label
	Critical bool
}

// Run is the outcome of one prompt version over one dataset version.
type Run struct {
	PromptVersion  string          `json:"prompt_version"`
	DatasetVersion string          `json:"dataset_version"`
	Passed         map[string]bool `json:"passed"`
}

// Score is the fraction of examples passed.
func (r Run) Score() float64 {
	if len(r.Passed) == 0 {
		return 0
	}
	n := 0
	for _, ok := range r.Passed {
		if ok {
			n++
		}
	}
	return float64(n) / float64(len(r.Passed))
}

// Decision is the gate's answer and why.
type Decision struct {
	Ship    bool
	Fixed   []string // failed before, pass now
	Broken  []string // passed before, fail now
	Reasons []string // why it was blocked
}
