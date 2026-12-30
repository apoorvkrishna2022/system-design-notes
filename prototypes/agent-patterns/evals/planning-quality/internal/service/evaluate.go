// Package service scores plans. It also holds the two naive scorers the demo
// compares against.
package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/planning-quality/internal/domain"
)

// MaxPlanSteps bounds a plan; model output is untrusted.
const MaxPlanSteps = 30

// ParsePlan reads one action name per line, ignoring list markers like "1." or "-".
func ParsePlan(text string) ([]string, error) {
	var plan []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "0123456789.-) "))
		if line == "" {
			continue
		}
		if len(plan) == MaxPlanSteps {
			return nil, fmt.Errorf("plan longer than %d steps", MaxPlanSteps)
		}
		plan = append(plan, line)
	}
	if len(plan) == 0 {
		return nil, errors.New("empty plan")
	}
	return plan, nil
}

// simulate walks the plan and stops at the first step that cannot run.
func simulate(w domain.World, plan []string) domain.Report {
	r := domain.Report{Steps: len(plan), GoalTotal: len(w.Goal)}
	for _, name := range plan {
		if _, ok := w.Action(name); !ok {
			r.Unknown = append(r.Unknown, name)
		}
	}
	state := w.Init.Clone()
	for i, name := range plan {
		a, ok := w.Action(name)
		if !ok {
			r.FailedStep, r.FailedWhy = i+1, "no such action "+name
			break
		}
		if missing := a.Missing(state); len(missing) > 0 {
			r.FailedStep, r.FailedWhy = i+1, name+" "+strings.Join(missing, ", ")
			break
		}
		state = a.Apply(state)
		for _, inv := range w.Invariants {
			if !inv.Holds(state) {
				r.Violations = append(r.Violations, fmt.Sprintf("step %d %s: %s", i+1, name, inv.Name))
			}
		}
	}
	for _, f := range w.Goal {
		if state[f] {
			r.GoalMet++
		}
	}
	return r
}

// ShortestPlan is breadth-first search over states that never break a rule, so
// the first time the goal appears is by the fewest possible actions. It works
// only because this world is tiny: the state space grows exponentially.
func ShortestPlan(w domain.World) ([]string, bool) {
	type node struct {
		state domain.State
		plan  []string
	}
	queue := []node{{state: w.Init.Clone()}}
	seen := map[string]bool{w.Init.Key(): true}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if !slices.ContainsFunc(w.Goal, func(f string) bool { return !n.state[f] }) {
			return n.plan, true
		}
		for _, a := range w.Actions {
			if len(a.Missing(n.state)) > 0 {
				continue
			}
			next := a.Apply(n.state)
			if seen[next.Key()] || slices.ContainsFunc(w.Invariants, func(i domain.Invariant) bool { return !i.Holds(next) }) {
				continue
			}
			seen[next.Key()] = true
			queue = append(queue, node{next, append(slices.Clone(n.plan), a.Name)})
		}
	}
	return nil, false
}

// Evaluate produces the full report for a plan.
func Evaluate(w domain.World, plan []string) domain.Report {
	r := simulate(w, plan)
	if best, ok := ShortestPlan(w); ok {
		r.OptimalLen = len(best)
	}
	if !r.Valid() {
		return r
	}
	// Greedily delete steps that are not needed. Pairs such as drain+restore
	// only disappear together, so pairs are tried too.
	keep := make([]bool, len(plan))
	for i := range keep {
		keep[i] = true
	}
	without := func() []string {
		var out []string
		for i, name := range plan {
			if keep[i] {
				out = append(out, name)
			}
		}
		return out
	}
	try := func(idx ...int) {
		for _, i := range idx {
			if !keep[i] {
				return
			}
		}
		for _, i := range idx {
			keep[i] = false
		}
		if simulate(w, without()).Valid() {
			for _, i := range idx {
				r.Redundant = append(r.Redundant, i+1)
			}
			return
		}
		for _, i := range idx {
			keep[i] = true
		}
	}
	for i := range plan {
		try(i)
	}
	for i := range plan {
		for j := i + 1; j < len(plan); j++ {
			try(i, j)
		}
	}
	slices.Sort(r.Redundant)
	return r
}

// ActionF1 is the naive "did it mention the right things" score: it compares
// the two plans as bags of actions and ignores order completely.
func ActionF1(plan, reference []string) float64 {
	left := map[string]int{}
	for _, a := range reference {
		left[a]++
	}
	hit := 0
	for _, a := range plan {
		if left[a] > 0 {
			left[a]--
			hit++
		}
	}
	if len(plan)+len(reference) == 0 {
		return 1
	}
	return 2 * float64(hit) / float64(len(plan)+len(reference))
}

// ExactMatch is the other naive score: identical to one reference or wrong.
func ExactMatch(plan, reference []string) bool { return slices.Equal(plan, reference) }
