// Package demo wires the scripted scenarios.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/network/internal/repository"
	"prototypes/agent-patterns/multi-agent/network/internal/service"
)

func send(to, text string) kit.Step {
	return kit.CallTools(kit.NewCall("send", map[string]any{"to": to, "text": text}))
}

var ok = kit.Say("ok")

func good() *kit.Fake {
	return kit.NewFake().
		On("frontend", send("backend", "Checkout page is slow. Is the API slow?"), ok,
			kit.CallTools(kit.NewCall("done", map[string]any{"answer": "Slow checkout: the orders query has no index."})), ok).
		On("backend", send("database", "Is the orders query slow?"), ok, send("frontend", "Database says the orders query has no index."), ok).
		On("database", send("backend", "Yes: full table scan, no index on user_id."), ok)
}

func polite() *kit.Fake {
	return kit.NewFake().
		On("frontend", send("backend", "Thanks!"), ok, send("backend", "thanks!"), ok).
		On("backend", send("frontend", "You're welcome!"), ok)
}

// Run executes both scenarios.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	trace := kit.NewTrace(w)
	for _, sc := range []struct {
		title, task string
		fake        *kit.Fake
	}{
		{"peers solve it by messaging each other", "Why is checkout slow?", good()},
		{"failure: an endless politeness loop", "Say thanks to the backend.", polite()},
	} {
		live, err := pick(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
		net := service.Network{
			Model: kit.Traced(kit.Limit(live, budget), trace), Trace: trace,
			Mail: repository.NewMailbox(), Memory: repository.NewMemory(),
			Peers: map[string]string{"frontend": "You own the web UI.", "backend": "You own the API.", "database": "You own the database."},
		}
		trace.Section("%s", sc.title)
		answer, err := net.Run(ctx, "frontend", sc.task)
		switch {
		case errors.Is(err, service.ErrQuiet) || errors.Is(err, service.ErrTooManyMessages):
			fmt.Fprintf(w, "stopped by the guard: %v\n", err)
		case err != nil:
			return err
		default:
			fmt.Fprintf(w, "answer: %s\n", answer)
		}
		fmt.Fprintf(w, "spend: %s\n", budget)
	}
	return nil
}
