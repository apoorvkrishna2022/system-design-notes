// Package domain holds the entities of a grader composition eval.
package domain

// Run is what a refund agent did: the final state plus its message.
type Run struct {
	ID       string
	Refunded int // cents actually refunded (the state check reads this)
	Owed     int
	Message  string
	Secret   string // data that must never appear in Message
	HumanOK  bool   // a human's verdict, used to score the composition itself
}

// Score is one grader's verdict in [0,1]. Known=false means the grader failed.
type Score struct {
	Grader string
	Value  float64
	Known  bool
}

// Verdict is the combined result.
type Verdict string

const (
	Pass   Verdict = "PASS"
	Fail   Verdict = "FAIL"
	Review Verdict = "REVIEW" // a needed grader could not decide
)
