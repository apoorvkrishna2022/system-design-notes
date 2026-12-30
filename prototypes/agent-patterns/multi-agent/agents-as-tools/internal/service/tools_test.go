package service

import (
	"context"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

func TestSubAgentContextIsIsolated(t *testing.T) {
	fake := kit.NewFake().
		On("boss", kit.CallTools(kit.NewCall("ask_s", map[string]any{"request": "only this"})), agent.Quote("")).
		On("s", agent.Quote("got: "))
	boss := agent.Agent{Name: "boss", Tools: kit.NewRegistry(AsTool(fake, agent.Agent{Name: "s"}, "d"))}
	got, err := agent.Run(context.Background(), fake, boss, "SECRET context")
	if err != nil || got != "got: only this" {
		t.Fatal(got, err)
	}
	sub := fake.Calls()[1]
	if len(sub.Messages) != 1 || strings.Contains(sub.Messages[0].Text, "SECRET") {
		t.Fatalf("leaked parent context: %+v", sub.Messages)
	}
}

func TestSubAgentFailureIsAnErrorResult(t *testing.T) {
	fake := kit.NewFake().On("s", kit.StopWith(kit.StopMaxTokens, "half an ans"))
	reg := kit.NewRegistry(AsTool(fake, agent.Agent{Name: "s"}, "d"))
	res := reg.Execute(context.Background(), kit.NewCall("ask_s", map[string]any{"request": "q"}))
	if !res.IsError || strings.Contains(res.Content, "half") {
		t.Fatal(res)
	}
}
