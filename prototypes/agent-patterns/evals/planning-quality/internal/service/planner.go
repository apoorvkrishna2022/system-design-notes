package service

import (
	"context"
	"strings"

	"prototypes/agent-patterns/evals/planning-quality/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// MaxRevisions bounds the plan, check, revise loop.
const MaxRevisions = 3

// Attempt is one plan the model produced and its score.
type Attempt struct {
	Plan   []string
	Report domain.Report
}

// Prompt describes the whole world to the planner.
func Prompt(w domain.World) string {
	var b strings.Builder
	b.WriteString("Write a plan, one action name per line, nothing else.\n")
	b.WriteString("Goal: " + strings.Join(w.Goal, ", ") + "\nTrue now: " + w.Init.Key() + "\nActions:\n")
	for _, a := range w.Actions {
		b.WriteString("- " + a.Name + ": needs [" + strings.Join(a.Need, " ") + "] forbids [" + strings.Join(a.Forbid, " ") +
			"] adds [" + strings.Join(a.Adds, " ") + "] deletes [" + strings.Join(a.Deletes, " ") + "]\n")
	}
	for _, i := range w.Invariants {
		b.WriteString("Rule: " + i.Name + "\n")
	}
	return b.String()
}

// feedback turns a report into text a planner can act on.
func feedback(r domain.Report) string {
	var parts []string
	if r.FailedStep > 0 {
		parts = append(parts, "a step failed: "+r.FailedWhy)
	}
	parts = append(parts, r.Violations...)
	if r.GoalMet < r.GoalTotal {
		parts = append(parts, "goal not reached")
	}
	return "The plan is invalid: " + strings.Join(parts, "; ") + ". Send a corrected plan."
}

// PlanWithFeedback asks for a plan and, while the simulator rejects it, sends
// the reason back. The first attempt's score is the planner's own quality; the
// final one is the quality of planner plus validator. Report both.
func PlanWithFeedback(ctx context.Context, m kit.Model, w domain.World) ([]Attempt, error) {
	history := []kit.Message{kit.User(Prompt(w))}
	var out []Attempt
	for range MaxRevisions {
		resp, err := m.Complete(ctx, kit.Request{Agent: "planner", Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return out, err
		}
		history = append(history, resp.Message)
		plan, err := ParsePlan(resp.Message.Text)
		if err != nil {
			history = append(history, kit.User(err.Error()+". Send a corrected plan."))
			continue
		}
		r := Evaluate(w, plan)
		out = append(out, Attempt{plan, r})
		if r.Valid() {
			break
		}
		history = append(history, kit.User(feedback(r)))
	}
	return out, nil
}
