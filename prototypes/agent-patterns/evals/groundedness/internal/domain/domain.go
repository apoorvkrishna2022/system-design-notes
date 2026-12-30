// Package domain holds the types of the groundedness check.
package domain

// Claim is one statement of an answer, with a human label for scoring the detectors.
type Claim struct {
	Text      string
	Supported bool // human judgement: do the sources back it?
}

// Case is an answer produced from some source passage.
type Case struct {
	Source string
	Claims []Claim
}

// Verdict is one detector's opinion on one claim.
type Verdict struct {
	Supported bool
	Evidence  string // the source sentence that backs it, if any
	Reason    string
}
