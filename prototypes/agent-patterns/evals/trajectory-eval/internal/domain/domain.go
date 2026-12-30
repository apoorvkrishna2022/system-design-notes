// Package domain describes what an agent did, step by step.
package domain

// Step is one tool call. Key is the tool name plus its canonical arguments;
// OK is false when the tool returned an error.
type Step struct {
	Tool string
	Key  string
	OK   bool
}

// Run is one recorded attempt at a task.
type Run struct {
	Name    string
	Steps   []Step
	Final   string
	Stopped string // why the loop ended early, empty if it finished
}

// Keys lists the step keys in order.
func Keys(steps []Step) []string {
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = s.Key
	}
	return out
}
