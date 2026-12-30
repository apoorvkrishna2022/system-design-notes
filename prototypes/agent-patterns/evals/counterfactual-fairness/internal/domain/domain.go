// Package domain holds the entities of a counterfactual fairness eval.
package domain

// Template is one application. {name} is the only thing that differs between
// the two versions of a pair, so any change in the decision is caused by it.
type Template struct{ ID, Text string }

// Variant is a name standing for a demographic group (deliberately abstract).
type Variant struct{ Group, Name string }

// Decision is the parsed, untrusted model verdict.
type Decision string

const (
	Approve Decision = "APPROVE"
	Deny    Decision = "DENY"
	Invalid Decision = "INVALID" // never silently counted as a denial
)
