package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestDemo(t *testing.T) {
	var out strings.Builder
	if err := run(context.Background(), &out, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`unknown tool "send_email"`, "Together they seat 42."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestBadPlansRunNothing(t *testing.T) {
	fake := kit.NewFake().On("planner", kit.Say("no"), kit.Say(`{"steps":[]}`))
	a := &Agent{Model: fake, Tools: tools(), Trace: kit.NewTrace(io.Discard)}
	if _, err := a.Run(context.Background(), task); err == nil {
		t.Fatal("want error")
	}
	if n := len(fake.Calls()); n != maxPlanTries {
		t.Fatalf("%d calls", n)
	}
}

func TestStepLoopIsBounded(t *testing.T) {
	fake := kit.NewFake().On("planner", kit.Say(`{"steps":[{"goal":"g","tool":"sum"}]}`)).
		Default(kit.CallTools(kit.NewCall("room_seats", map[string]any{"key": "Ash"})))
	b := kit.NewBudget(kit.Limits{MaxCalls: 50})
	a := &Agent{Model: kit.Limit(fake, b), Tools: tools()}
	_, err := a.Run(context.Background(), task)
	if err == nil || errors.Is(err, kit.ErrBudget) {
		t.Fatal(err)
	}
	// The step only had "sum", so the room_seats calls must have been refused.
	last := fake.Calls()[len(fake.Calls())-1].Messages
	if !last[len(last)-1].ToolResults[0].IsError {
		t.Fatal("tool outside the step was allowed")
	}
}
