// Package service repeats tasks and computes the statistics.
package service

import (
	"context"
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/repeated-trials/internal/domain"
	"prototypes/agent-patterns/evals/repeated-trials/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Run gives every task to the agent n times, each with a fresh conversation,
// and records whether the reply was right.
func Run(ctx context.Context, m kit.Model, res repository.Results, agent, system string, tasks []domain.Task, n int) error {
	for _, task := range tasks {
		for i := range n {
			reply, err := kit.Ask(ctx, m, agent+"/"+task.ID, system, task.Prompt)
			if err != nil {
				return fmt.Errorf("%s %s trial %d: %w", agent, task.ID, i+1, err)
			}
			res.Record(agent, task.ID, strings.TrimSpace(reply) == task.Want)
		}
	}
	return nil
}
