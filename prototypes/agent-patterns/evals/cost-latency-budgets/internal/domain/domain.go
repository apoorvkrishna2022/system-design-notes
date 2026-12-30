// Package domain holds measurements, prices and budgets.
package domain

import "time"

// Task is a prompt with a code-checkable answer.
type Task struct{ ID, Prompt, Want string }

// Sample is what one task cost under one configuration.
type Sample struct {
	Config, TaskID string
	Correct        bool
	Tokens         int
	CostUSD        float64
	Latency        time.Duration
}

// Price is per million tokens.
type Price struct{ Input, Output float64 }

// Budget is the service level a configuration must meet. Accuracy alone never
// decides.
type Budget struct {
	MinAccuracy float64
	MaxP95      time.Duration
	MaxMeanCost float64
}

// Report is the aggregate for one configuration.
type Report struct {
	Config         string
	Accuracy       float64
	Mean, P50, P95 time.Duration
	MeanCost       float64
	Violations     []string
}
