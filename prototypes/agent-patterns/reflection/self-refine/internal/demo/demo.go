// Package demo narrates a refinement run that gets worse before it stops.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
	"prototypes/agent-patterns/reflection/self-refine/internal/repository"
	"prototypes/agent-patterns/reflection/self-refine/internal/service"
)

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	score := func(c, s, b int, advice string) kit.Step {
		return kit.Say(fmt.Sprintf(`{"scores":{"clarity":%d,"specificity":%d,"brevity":%d},"advice":%q}`, c, s, b, advice))
	}
	fake := kit.NewFake(
		kit.Say("fix bug"), score(2, 1, 5, "say which bug"),
		kit.Say("fix nil pointer crash when cart is empty"), score(5, 4, 4, "mention the module"),
		kit.Say("in the checkout module, fix the nil pointer crash that happens whenever a customer's cart is empty"),
		score(4, 5, 2, "too long"),
		kit.Say("checkout: fix stuff"), score(9, 9, 9, "perfect"), // out of range: discarded
	)
	model, trace, budget, err := shared.Setup(w, opts, fake, 12)
	if err != nil {
		return err
	}
	drafts := &repository.Memory{}
	trace.Section("Refine a commit message (target 15/15, patience 2)")
	best, stop, err := service.Refiner{Model: model, Drafts: drafts, Target: 15, MaxIter: 5, Patience: 2}.
		Run(ctx, "Write a commit subject for the empty-cart crash in checkout.")
	if err != nil {
		return err
	}
	trace.Section("Score history (totals added by code)")
	for _, d := range drafts.All() {
		total := "unusable feedback"
		if d.Scores != nil {
			total = fmt.Sprintf("%2d/15", d.Total)
		}
		fmt.Fprintf(w, "%d. %-17s %s\n", d.Iteration, total, d.Text)
	}
	fmt.Fprintf(w, "stopped: %s; returned draft %d: %q (%s)\n", stop, best.Iteration, best.Text, budget)
	if all := drafts.All(); all[len(all)-1].Iteration != best.Iteration {
		fmt.Fprintln(w, "The last draft was not the best one, so it was not returned.")
	}
	return nil
}
