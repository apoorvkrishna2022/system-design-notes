// Package demo narrates tool-checked critique, bad tool calls, and a verdict
// that skipped the tools.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/critic/internal/repository"
	"prototypes/agent-patterns/reflection/critic/internal/service"
	"prototypes/agent-patterns/reflection/internal/shared"
)

const question = "How many watts do all servers in hall B draw?"

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	facts := repository.Memory{"hall_b_racks": 12, "servers_per_rack": 20, "watts_per_server": 350}
	lookup := func(k string) kit.ToolCall { return kit.NewCall("lookup", map[string]any{"key": k}) }
	calc := func(e string) kit.ToolCall { return kit.NewCall("calc", map[string]any{"expression": e}) }
	// The final reply quotes the last tool result, so the number is computed, not scripted.
	verdict := func(req kit.Request) (*kit.Response, error) {
		r := req.Messages[len(req.Messages)-1].ToolResults[0]
		return kit.Say(`{"answer":` + r.Content + `,"critique":"checked against the inventory and recomputed"}`)(req)
	}
	gather := kit.CallTools(lookup("hall_b_racks"), lookup("servers_per_rack"), lookup("watts_per_server"))

	scenarios := []struct {
		title string
		steps []kit.Step
	}{
		{"1. The draft is wrong; the tools show it", []kit.Step{
			kit.Say("About 70000 watts."), gather, kit.CallTools(calc("12*20*350")), verdict}},
		{"2. Failure: bad tool calls come back as errors and are corrected", []kit.Step{
			kit.Say("About 70000 watts."),
			kit.CallTools(lookup("hall_z_racks"), calc("os.Exit(1)"), kit.NewCall("shell", map[string]any{"cmd": "ls"})),
			gather, kit.CallTools(calc("12*20*350")), verdict}},
		{"3. Failure: the critic approves without checking; code refuses", []kit.Step{
			kit.Say("About 70000 watts."),
			kit.Say(`{"answer":70000,"critique":"looks right"}`),
			kit.Say(`{"answer":70000,"critique":"I am confident"}`),
			kit.Say(`{"answer":70000,"critique":"really"}`),
			kit.Say(`{"answer":70000,"critique":"final answer"}`)}},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, kit.NewFake(s.steps...), 8)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		c := service.Critic{Model: model, Tools: service.Tools(facts), MaxTurns: 4}
		res, err := c.Run(ctx, question)
		switch {
		case errors.Is(err, service.ErrUnverified):
			fmt.Fprintf(w, "no answer returned: %v (%d verdicts rejected; %s)\n", err, res.Rejected, budget)
		case err != nil:
			return err
		default:
			fmt.Fprintf(w, "verified answer: %d watts (draft said %q; %s)\n", res.Answer, res.Draft, budget)
		}
	}
	return nil
}
