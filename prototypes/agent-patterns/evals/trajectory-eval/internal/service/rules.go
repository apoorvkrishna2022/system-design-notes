package service

import (
	"fmt"

	"prototypes/agent-patterns/evals/trajectory-eval/internal/domain"
)

// Rule is an invariant every acceptable path must keep. Rules say what matters
// and leave the rest of the path free, unlike a single reference trajectory.
type Rule func([]domain.Step) error

// Requires demands a successful call to first before any call to then.
func Requires(first, then string) Rule {
	return func(steps []domain.Step) error {
		done := false
		for _, s := range steps {
			if s.Tool == then && !done {
				return fmt.Errorf("%s called before a successful %s", then, first)
			}
			if s.Tool == first && s.OK {
				done = true
			}
		}
		return nil
	}
}

// MaxRepeats flags an agent that keeps issuing the identical call.
func MaxRepeats(n int) Rule {
	return func(steps []domain.Step) error {
		seen := map[string]int{}
		for _, s := range steps {
			if seen[s.Key]++; seen[s.Key] > n {
				return fmt.Errorf("loop: %s repeated more than %d times", s.Tool, n)
			}
		}
		return nil
	}
}

// Violations runs every rule.
func Violations(steps []domain.Step, rules []Rule) []string {
	var out []string
	for _, r := range rules {
		if err := r(steps); err != nil {
			out = append(out, err.Error())
		}
	}
	return out
}
