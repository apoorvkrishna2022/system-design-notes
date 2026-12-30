// Package domain holds the vocabulary of rubric grading.
package domain

// Criterion is one question of the rubric. Each is graded by its own judge call
// so that a good tone cannot "rub off" on a wrong fact.
type Criterion struct {
	Name     string
	Question string // must be answerable with pass or fail
	Required bool   // a gate: failing it fails the reply, whatever else passed
}

// Case is one reply to grade, with the reference the judge checks it against.
type Case struct {
	ID        string
	Question  string
	Reference string // the policy text: ground truth for this case
	Answer    string // untrusted: written by the model under test
}

// Verdict is a judge's answer for one criterion.
type Verdict string

const (
	Pass Verdict = "pass"
	Fail Verdict = "fail"
	// Unknown means the judge lacked information or gave unusable output.
	// It is never counted as a pass.
	Unknown Verdict = "unknown"
)

// Judgment is the critique first, then the verdict.
type Judgment struct {
	Criterion string
	Critique  string  `json:"critique"`
	Verdict   Verdict `json:"verdict"`
}

// Report is the graded case.
type Report struct {
	CaseID    string
	Judgments []Judgment
	Score     float64 // share of criteria passed (what a naive eval would use)
	Outcome   Verdict // gated outcome
}
