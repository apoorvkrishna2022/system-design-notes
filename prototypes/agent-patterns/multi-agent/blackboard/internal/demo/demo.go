// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/blackboard/internal/domain"
	"prototypes/agent-patterns/multi-agent/blackboard/internal/repository"
	"prototypes/agent-patterns/multi-agent/blackboard/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func post(k, v string) kit.Step { return kit.Say(fmt.Sprintf(`{"key":%q,"value":%q}`, k, v)) }

// sources are listed "backwards" on purpose: the run order comes from the data.
var sources = []domain.Source{
	{Name: "fixer", System: "Propose a fix.", Reads: []string{"cause"}, Writes: "fix"},
	{Name: "correlator", System: "Find the root cause.", Reads: []string{"errors", "latency"}, Writes: "cause"},
	{Name: "metrics", System: "Read the metrics.", Reads: []string{"alert"}, Writes: "latency"},
	{Name: "logs", System: "Read the logs.", Reads: []string{"alert"}, Writes: "errors"},
}

func good() *kit.Fake {
	return kit.NewFake().
		On("metrics", post("latency", "p99 rose from 200ms to 4s at 10:02")).
		On("logs", post("fix", "restart everything"), post("errors", "connection pool exhausted since 10:02")). // failure first
		On("correlator", post("cause", "slow queries hold connections until the pool is empty")).
		On("fixer", post("fix", "add the missing index and set a query timeout"))
}

func broken() *kit.Fake {
	return kit.NewFake().
		On("metrics", post("latency", "p99 rose"), post("latency", "p99 rose")).
		On("logs", kit.Say("I could not open the logs."), kit.Say("Still cannot."))
}

// Run executes both incidents.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	trace := kit.NewTrace(w)
	for _, sc := range []struct {
		title string
		fake  *kit.Fake
	}{{"incident solved opportunistically", good()}, {"failure: one source cannot contribute, so the board stalls", broken()}} {
		live, err := pick(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
		board := repository.NewMemory()
		if err := board.Post(domain.Entry{Key: "alert", Value: "checkout is timing out", Author: "monitor"}); err != nil {
			return err
		}
		c := service.Controller{Model: kit.Traced(kit.Limit(live, budget), trace), Board: board, Sources: sources, Trace: trace}
		trace.Section("%s", sc.title)
		fix, err := c.Solve(ctx, "fix")
		switch {
		case errors.Is(err, service.ErrStalled):
			fmt.Fprintf(w, "stopped: %v\n", err)
		case err != nil:
			return err
		default:
			fmt.Fprintf(w, "fix: %s\n", fix)
		}
		for _, e := range board.Entries() {
			trace.Log(e.Author, "board", "%s = %s", e.Key, e.Value)
		}
		fmt.Fprintf(w, "spend: %s\n", budget)
	}
	return nil
}
