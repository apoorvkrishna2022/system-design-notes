// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/repository"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/service"
)

const note = "Trip to client: cab 650, lunch 420, printing 80. Total 1150."

func script() *kit.Fake {
	return kit.NewFake().
		On("extract",
			kit.Say(`{"items":[{"name":"cab","amount":650},{"name":"lunch","amount":420}],"total":1150}`), // dropped a line
			kit.Say(`{"items":[{"name":"cab","amount":650},{"name":"lunch","amount":420},{"name":"printing","amount":80}],"total":1150}`)).
		On("categorise", kit.Say(`{"items":[{"name":"cab","amount":650,"category":"travel"},{"name":"lunch","amount":420,"category":"meals"},{"name":"printing","amount":80,"category":"office"}],"total":1150}`)).
		On("summarise", kit.Say("Client trip claim: 3 items, total 1150 rupees."))
}

// Run executes the pipeline.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
	pipe := service.Pipeline{
		Model: kit.Traced(kit.Limit(live, budget), trace), Artifacts: repository.NewMemory(), Retries: 1,
		Stages: []service.Stage{
			{Agent: agent.Agent{Name: "extract", System: `Turn the note into JSON {"items":[{"name","amount"}],"total"}. JSON only.`}, Gate: service.ExtractGate},
			{Agent: agent.Agent{Name: "categorise", System: "Add a category (travel, meals or office) to every item. Return the same JSON."}, Gate: service.CategoriseGate},
			{Agent: agent.Agent{Name: "summarise", System: "Write a one-line summary including the total."}, Gate: service.SummaryGate},
		},
	}
	trace.Section("extract -> gate -> categorise -> gate -> summarise -> gate")
	out, err := pipe.Run(ctx, "claim-1", note)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nresult: %s\n", out)
	trace.Section("same run again: every stage is already stored")
	before, _ := budget.Used()
	if _, err := pipe.Run(ctx, "claim-1", note); err != nil {
		return err
	}
	after, _ := budget.Used()
	fmt.Fprintf(w, "model calls on rerun: %d\nspend: %s\n", after-before, budget)
	return nil
}
