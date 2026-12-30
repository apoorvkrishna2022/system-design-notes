package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/critic/internal/repository"
)

func TestVerdictNeedsEvidence(t *testing.T) {
	tools := Tools(repository.Memory{"a": 6})
	call := kit.CallTools(kit.NewCall("lookup", map[string]any{"key": "a"}))
	ok := kit.Say(`{"answer":6,"critique":""}`)
	wrong := kit.Say(`{"answer":7,"critique":""}`)

	res, err := Critic{Model: kit.NewFake(kit.Say("d"), wrong, call, ok), Tools: tools, MaxTurns: 3}.Run(context.Background(), "q")
	if err != nil || res.Answer != 6 || res.Rejected != 1 {
		t.Fatal(res, err)
	}
	_, err = Critic{Model: kit.NewFake(kit.Say("d"), call, wrong, wrong), Tools: tools, MaxTurns: 3}.Run(context.Background(), "q")
	if !errors.Is(err, ErrUnverified) {
		t.Fatal(err)
	}
}

func TestBadCallsAreErrors(t *testing.T) {
	tools := Tools(repository.Memory{})
	for _, c := range []kit.ToolCall{
		kit.NewCall("lookup", map[string]any{"key": "../etc"}),
		kit.NewCall("calc", map[string]any{"expression": "exec(1)"}),
		kit.NewCall("shell", nil),
	} {
		if r := tools.Execute(context.Background(), c); !r.IsError || strings.TrimSpace(r.Content) == "" {
			t.Error(c.Name, r)
		}
	}
}
