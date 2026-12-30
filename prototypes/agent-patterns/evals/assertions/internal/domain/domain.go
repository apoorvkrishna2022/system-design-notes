// Package domain holds the values of the assertion eval. It imports no other layer.
package domain

// Kind says which family of assertion a case uses.
type Kind string

const (
	Exact  Kind = "exact"
	Regex  Kind = "regex"
	Schema Kind = "schema"
)

// Case is one prompt and what a correct reply must look like.
type Case struct {
	ID     string
	Prompt string
	Kind   Kind
	Want   string // exact text, or a regex pattern; unused for schema
}

// Verdict is the outcome of one assertion on one reply.
type Verdict struct {
	Pass   bool
	Reason string
}

// Result pairs the naive and the strict grade of the same reply.
type Result struct {
	Case          Case
	Reply         string
	Naive, Strict Verdict
}

// Fooled reports a disagreement: the naive check got this reply wrong.
func (r Result) Fooled() bool { return r.Naive.Pass != r.Strict.Pass }
