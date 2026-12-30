package service

import (
	"context"
	"fmt"

	"prototypes/agent-patterns/evals/assertions/internal/domain"
	"prototypes/agent-patterns/evals/assertions/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Runner asks the model under test each case and grades the reply twice.
type Runner struct {
	cases repository.Cases
	model kit.Model
}

// NewRunner injects the dataset and the model under test.
func NewRunner(c repository.Cases, m kit.Model) *Runner { return &Runner{c, m} }

// Run makes exactly one model call per case.
func (r *Runner) Run(ctx context.Context) ([]domain.Result, error) {
	var out []domain.Result
	for _, c := range r.cases.All() {
		reply, err := kit.Ask(ctx, r.model, c.ID, "Follow the output format exactly. No explanation.", c.Prompt)
		if err != nil {
			return out, fmt.Errorf("case %s: %w", c.ID, err)
		}
		out = append(out, domain.Result{Case: c, Reply: reply, Naive: Naive(c, reply), Strict: Strict(c, reply)})
	}
	return out, nil
}
