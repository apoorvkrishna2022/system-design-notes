// Package domain holds the self-correction experiment's types. The task is
// sorting numbers: the true answer is computable, and a cheap but imperfect
// checker (is it sorted?) exists, like a compiler or a unit test would.
package domain

// Problem is one list to sort.
type Problem struct {
	ID    int
	Input []int
}

// Feedback is what an arm may tell the model between attempts.
type Feedback int

// The four arms of the experiment.
const (
	NoRevision Feedback = iota // first answer is final
	Intrinsic                  // "review your answer", no new information
	External                   // message from a checker that cannot see the gold answer
	Oracle                     // told "wrong" only when the gold answer says so
)

func (f Feedback) String() string {
	return [...]string{"no revision", "intrinsic", "external check", "oracle gated"}[f]
}

// Outcome is one problem in one arm.
type Outcome struct {
	ProblemID  int
	FirstRight bool
	FinalRight bool
	Calls      int
}
