// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/agents-as-tools/internal/domain"
	"prototypes/agent-patterns/multi-agent/agents-as-tools/internal/repository"
	"prototypes/agent-patterns/multi-agent/agents-as-tools/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func script() *kit.Fake {
	ask := func(who, q string) kit.ToolCall { return kit.NewCall("ask_"+who, map[string]any{"request": q}) }
	return kit.NewFake().
		On("manager",
			kit.CallTools(ask("orders", "Can they return it?")), // failure: relies on context the specialist never saw
			kit.CallTools(ask("orders", "What is in order A-12 and when was it delivered?")),
			kit.CallTools(ask("policy", "What is the return window for headphones?")),
			agent.Quote("From the specialists: ")).
		On("orders",
			kit.Say("I cannot tell which order 'it' is. Please give me the order id."),
			kit.CallTools(kit.NewCall("get_order", map[string]any{"id": "A-12"})),
			agent.Quote("")).
		On("policy", kit.CallTools(kit.NewCall("get_policy", map[string]any{"item": "headphones"})), agent.Quote(""))
}

// Run executes the scenario.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 14})
	model := kit.Traced(kit.Limit(live, budget), trace)
	shop := repository.NewShop(
		[]domain.Order{{ID: "A-12", Item: "headphones", DaysAgo: 9}},
		[]domain.Policy{{Item: "headphones", WindowDays: 14}})
	manager := agent.Agent{
		Name:   "manager",
		System: "You talk to the customer. Ask specialists, then answer yourself.",
		Tools:  kit.NewRegistry(service.Specialists(shop, shop, model)...),
	}
	trace.Section("manager calls specialists like functions and writes the answer")
	answer, err := agent.Run(ctx, model, manager, "Customer: I want to return order A-12. Can I?")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nanswer: %s\nspend: %s\n", answer, budget)
	return nil
}
