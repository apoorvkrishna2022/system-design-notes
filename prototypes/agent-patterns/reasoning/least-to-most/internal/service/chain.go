// Package service implements least-to-most prompting: decompose a problem into
// subproblems ordered from simplest to the original, then solve them in order,
// showing each solution to the next.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/least-to-most/internal/repository"
)

const maxSteps = 8

var (
	// ErrBadPlan means the decomposition is not usable.
	ErrBadPlan = errors.New("bad decomposition")
	// ErrBadStep means a subproblem could not be solved consistently.
	ErrBadStep = errors.New("subproblem failed its composition check")
)

const rules = `Translate robot commands to actions. "walk"->WALK, "jump"->JUMP, "left X"->LTURN before X, ` +
	`"twice"/"thrice" repeat, "A after B" means do B then A, "A and B" means A then B.`

// Chain holds the dependencies.
type Chain struct {
	model kit.Model
	store repository.Solutions
	trace *kit.Trace
}

// New builds a chain solver.
func New(m kit.Model, s repository.Solutions, tr *kit.Trace) *Chain {
	return &Chain{model: m, store: s, trace: tr}
}

// within reports whether needle occurs in hay as a run of whole words.
func within(needle, hay string) bool {
	return strings.Contains(" "+hay+" ", " "+needle+" ")
}

// CheckPlan enforces what makes a decomposition "least to most": every item is
// a part of the question, nothing comes before its own parts, and the question
// is last.
func CheckPlan(question string, plan []string) error {
	if len(plan) == 0 || len(plan) > maxSteps || plan[len(plan)-1] != question {
		return fmt.Errorf("%w: need 1-%d items ending in the question", ErrBadPlan, maxSteps)
	}
	for i, p := range plan {
		if p == "" || !within(p, question) {
			return fmt.Errorf("%w: %q is not part of the question", ErrBadPlan, p)
		}
		for _, earlier := range plan[:i] {
			if within(p, earlier) {
				return fmt.Errorf("%w: %q comes after %q, which contains it", ErrBadPlan, p, earlier)
			}
		}
	}
	return nil
}

// decompose asks for the plan.
func (c *Chain) decompose(ctx context.Context, question string) ([]string, error) {
	text, err := kit.Ask(ctx, c.model, "decompose",
		"List the sub-commands to solve first, simplest first, one per line, ending with the whole command.", question)
	if err != nil {
		return nil, err
	}
	var plan []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			plan = append(plan, l)
		}
	}
	return plan, CheckPlan(question, plan)
}

// Solve runs both stages.
func (c *Chain) Solve(ctx context.Context, question string) (string, error) {
	plan, err := c.decompose(ctx, question)
	if err != nil {
		return "", err
	}
	var answer string
	for _, sub := range plan {
		if a, ok := c.store.Get(sub); ok {
			c.trace.Log("", "reuse", "%s = %s", sub, a)
			answer = a
			continue
		}
		if answer, err = c.step(ctx, sub); err != nil {
			return "", err
		}
		c.store.Put(sub, answer)
	}
	return answer, nil
}

// step solves one subproblem with the earlier solutions in the prompt, and
// requires that solved parts reappear unchanged in the composed answer.
func (c *Chain) step(ctx context.Context, sub string) (string, error) {
	var prompt strings.Builder
	for _, s := range c.store.All() {
		fmt.Fprintf(&prompt, "%s = %s\n", s.Problem, s.Answer)
	}
	fmt.Fprintf(&prompt, "%s = ?", sub)
	complaint := ""
	for range 2 {
		text, err := kit.Ask(ctx, c.model, "solve", rules, prompt.String()+complaint)
		if err != nil {
			return "", err
		}
		answer := strings.Join(strings.Fields(text), " ")
		missing := ""
		for _, s := range c.store.All() {
			if within(s.Problem, sub) && !within(s.Answer, answer) {
				missing = s.Problem
			}
		}
		if missing == "" {
			return answer, nil
		}
		c.trace.Log("", "check", "answer lost the solution of %q", missing)
		complaint = fmt.Sprintf("\nYour last answer lost the solution of %q. Reuse it exactly.", missing)
	}
	return "", fmt.Errorf("%w: %q", ErrBadStep, sub)
}
