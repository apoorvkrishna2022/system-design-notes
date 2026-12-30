// Package domain describes golden tool-call cases.
package domain

// Expected is one call the agent ought to make. For every argument it lists all
// acceptable values (the format BFCL uses, since "Pune" and "Pune, IN" can both
// be right). A nil entry in the list means the argument may be left out.
type Expected struct {
	Name string
	Args map[string][]any
}

// Case is one prompt with its ground truth. No Expected calls means the right
// behaviour is to call nothing.
type Case struct {
	ID       string
	Prompt   string
	Expected []Expected
}

// Verdict is a grader's opinion of one case.
type Verdict struct {
	Pass   bool
	Reason string
}
