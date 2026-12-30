// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/group-chat/internal/repository"
	"prototypes/agent-patterns/multi-agent/group-chat/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func script() *kit.Fake {
	pick := func(n string) kit.Step { return kit.Say(`{"speaker":"` + n + `"}`) }
	return kit.NewFake().
		On("manager", pick("writer"), pick("writer") /* failure: same speaker again */, pick("writer"), pick("critic")).
		On("writer", kit.Say("Slogan: The fastest bikes on Earth."), kit.Say("Slogan: Grab a bike, skip the traffic.")).
		On("critic", kit.Say("'Fastest on Earth' cannot be proven. Drop the claim."), kit.Say("APPROVED, honest and short."))
}

// Run executes the chat.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 16})
	transcript := repository.NewMemory()
	chat := service.Chat{
		Model: kit.Traced(kit.Limit(live, budget), trace), Trace: trace, Transcript: transcript, Approver: "critic",
		Members: []service.Member{
			{Name: "writer", System: "You write slogans."},
			{Name: "critic", System: "You check claims. Start your reply with APPROVED when the latest slogan is good."},
		},
	}
	trace.Section("manager picks the speaker; all members read one transcript")
	final, err := chat.Run(ctx, "We need a slogan for our bike share.")
	if err != nil {
		return err
	}
	trace.Section("transcript")
	for _, t := range transcript.Turns() {
		trace.Log(t.Speaker, "said", "%s", t.Text)
	}
	fmt.Fprintf(w, "\naccepted: %s\nspend: %s\n", final, budget)
	return nil
}
