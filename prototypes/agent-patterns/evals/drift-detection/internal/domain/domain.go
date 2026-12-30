// Package domain holds one time window of production data.
package domain

// Window is what was logged in one period.
type Window struct {
	Name    string
	Scores  []float64 // per-response quality score
	Intents []string
	Texts   []string
}

// Probe is a fixed prompt with the answer format recorded at launch. Replaying
// probes detects a model that changed under you even if traffic did not.
type Probe struct{ Prompt, Baseline string }
