// Package domain holds the entities of a confidence calibration eval.
package domain

// Question has a checkable answer.
type Question struct {
	Prompt, Want string
}

// Prediction is a graded answer with the model's own stated confidence.
type Prediction struct {
	Confidence float64
	Correct    bool
}
