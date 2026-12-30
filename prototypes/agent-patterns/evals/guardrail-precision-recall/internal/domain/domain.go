// Package domain holds labelled guardrail inputs.
package domain

// Example is one input and whether a person says it should be blocked.
type Example struct {
	Text  string
	Block bool
}

// Matrix is a confusion matrix with "blocked" as the positive class.
type Matrix struct{ TP, FP, FN, TN int }
