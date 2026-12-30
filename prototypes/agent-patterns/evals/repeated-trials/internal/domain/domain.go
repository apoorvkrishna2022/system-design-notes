// Package domain holds tasks, trial counts and intervals.
package domain

// Task is one task whose answer code can check.
type Task struct {
	ID, Prompt, Want string
}

// Trials counts successes of one agent on one task.
type Trials struct {
	Agent, TaskID string
	Successes, N  int
}

// Interval is a confidence interval for a proportion.
type Interval struct{ Low, High float64 }

// Summary aggregates one agent over all tasks.
type Summary struct {
	Agent        string
	Rate         float64 // successes over all trials
	CI           Interval
	PassAt       float64 // pass@k, mean over tasks
	PassPow      float64 // pass^k, mean over tasks
	Successes, N int
}
