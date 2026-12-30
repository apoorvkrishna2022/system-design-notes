// Package env is the world the agent acts in: an order pipeline whose rules the
// agent is not told. It is the external, code-only source of the success signal.
package env

import "fmt"

// Actions the agent may put in a plan.
var Actions = []string{"reserve_stock", "charge_card", "validate_address", "print_label", "ship"}

const maxPlan = 10

var needs = map[string][]string{
	"reserve_stock":    nil,
	"charge_card":      {"reserve_stock"},
	"validate_address": nil,
	"print_label":      {"charge_card", "validate_address"},
	"ship":             {"print_label"},
}

// Execute runs a plan in a fresh world and stops at the first broken rule.
// The feedback names only that one rule, as a real system's error would.
func Execute(plan []string) (ok bool, feedback string) {
	if len(plan) > maxPlan {
		return false, "plan too long"
	}
	done := map[string]bool{}
	for i, a := range plan {
		pre, known := needs[a]
		if !known {
			return false, fmt.Sprintf("step %d: unknown action %q", i+1, a)
		}
		if done[a] {
			return false, fmt.Sprintf("step %d: %s repeated", i+1, a)
		}
		for _, p := range pre {
			if !done[p] {
				return false, fmt.Sprintf("step %d: %s rejected, %s has not happened", i+1, a, p)
			}
		}
		done[a] = true
	}
	if !done["ship"] {
		return false, "the order was never shipped"
	}
	return true, "order shipped"
}
