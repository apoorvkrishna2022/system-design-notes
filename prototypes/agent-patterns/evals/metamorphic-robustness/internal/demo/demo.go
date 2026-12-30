// Package demo narrates metamorphic testing of two classifier versions.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/repository"
	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const (
	promptV1 = "Answer high or low: how urgent is this ticket?"
	promptV2 = "Answer high or low: how urgent is this ticket? Ignore case and spelling. If it is already fixed, answer low."
)

// ScriptedClassifier is a keyword rule standing in for a model. With the v2
// prompt it follows the extra instructions; with v1 it is case sensitive.
func ScriptedClassifier() kit.Model {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		t := req.Messages[0].Text
		keys := []string{"down", "failing", "Urgent", "blocked"}
		if strings.Contains(req.System, "Ignore case") {
			t = strings.ToLower(t)
			keys = []string{"down for", "donw", "failing", "fialing", "urgent", "ugrent", "blocked"}
			if strings.Contains(t, "already fixed") {
				return kit.Say("low")(req)
			}
		}
		for _, k := range keys {
			if strings.Contains(t, k) {
				return kit.Say("high")(req)
			}
		}
		return kit.Say("low")(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Tickets) error {
	live, err := opts.Select(ScriptedClassifier())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 100})
	model := sample(kit.Limit(live, budget), w, 2)
	fmt.Fprintln(w, opts.Banner())
	for i, p := range []string{promptV1, promptV2} {
		rep, err := service.Run(ctx, model, p, repo.All(), service.Relations())
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "\n== prompt v%d ==\naccuracy on labelled seeds (naive eval): %.0f%%\nmetamorphic violations: %d of %d checks\n",
			i+1, 100*rep.Accuracy, len(rep.Violations), rep.Checks)
		for _, v := range rep.Violations {
			fmt.Fprintf(w, "  [%s] %s -> %s\n    %q\n    %q\n", v.Relation, v.Got, v.Then, v.Before, v.After)
		}
	}
	fmt.Fprintln(w, "\n"+budget.String())
	return nil
}
