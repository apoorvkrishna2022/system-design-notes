// Package service audits graders without a model, then checks pass rates with one.
package service

import (
	"context"
	"fmt"

	"prototypes/agent-patterns/evals/task-validation/internal/domain"
	"prototypes/agent-patterns/evals/task-validation/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Audit needs no model: it grades known-good and known-bad outputs.
func Audit(repo repository.Tasks) []domain.Finding {
	var out []domain.Finding
	for _, t := range repo.All() {
		add := func(format string, a ...any) {
			out = append(out, domain.Finding{TaskID: t.ID, Problem: fmt.Sprintf(format, a...)})
		}
		if len(t.Reference) == 0 {
			add("no reference solution: nobody has shown it can be solved")
		}
		for _, r := range t.Reference {
			if !t.Grade(r) {
				add("grader rejects the valid answer %q", r)
			}
		}
		for _, b := range t.KnownBad {
			if t.Grade(b) {
				add("grader accepts the bad answer %q", b)
			}
		}
	}
	return out
}

// Rate is a pass count per task.
type Rate struct {
	ID             string
	Passed, Trials int
}

// Trials runs each task n times. A task at zero is a suspect, not a verdict:
// read the transcripts before blaming the model or the task.
func Trials(ctx context.Context, m kit.Model, repo repository.Tasks, n int) ([]Rate, error) {
	var out []Rate
	for _, t := range repo.All() {
		r := Rate{ID: t.ID, Trials: n}
		for range n {
			text, err := kit.Ask(ctx, m, "subject", "Answer with the result only.", t.Prompt)
			if err != nil {
				return nil, err
			}
			if t.Grade(text) {
				r.Passed++
			}
		}
		out = append(out, r)
	}
	return out, nil
}
