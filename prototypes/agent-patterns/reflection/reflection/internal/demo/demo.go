// Package demo narrates three reflection runs.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/expr"
	"prototypes/agent-patterns/reflection/internal/shared"
	"prototypes/agent-patterns/reflection/reflection/internal/service"
)

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	no := func(issue string) kit.Step { return kit.Say(`{"approved":false,"issues":["` + issue + `"]}`) }
	yes := kit.Say(`{"approved":true,"issues":[]}`)

	scenarios := []struct {
		title, task string
		steps       []kit.Step
	}{
		{"1. The critic finds a real gap and the revision closes it",
			"Tell a customer their refund was approved. Include when the money arrives (5 business days).",
			[]kit.Step{
				kit.Say("Good news, your refund is approved."),
				no("does not say when the money arrives"),
				kit.Say("Good news, your refund is approved. The money arrives within 5 business days."),
				yes,
			}},
		{"2. Failure: a critic that never approves (stopped by stall detection)",
			"Name this log-rotation job in two words.",
			[]kit.Step{
				kit.Say("log rotator"),
				no("could be catchier"),
				kit.Say("log rotator"),
			}},
		{"3. Failure: the critic approves a wrong answer",
			"How many minutes are there from 09:50 to 11:20?",
			[]kit.Step{kit.Say("70"), yes}},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, kit.NewFake(s.steps...), 8)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		res, err := service.Reflector{Model: model, MaxRounds: 3}.Run(ctx, s.task)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "outcome: %s after %d critique(s); %s\nfinal:   %s\n", res.Stop, res.Rounds, budget, res.Draft)
	}
	real, err := expr.Eval("(11*60+20) - (9*60+50)", nil)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nChecked in code, outside the loop: scenario 3's true answer is %d minutes.\n"+
		"\"approved\" is an opinion from the same model. For facts and sums use an external check\n"+
		"(see ../critic and ../generator-verifier).\n", real)
	return nil
}
