package main

import (
	"context"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestBothAgentsAgreeAndCodeUsesFewerCalls(t *testing.T) {
	ctx := context.Background()
	j, c := jsonScript(), kit.NewFake(kit.Say(goodProgram), quoteOutput)
	a, err := jsonAgent(ctx, j)
	if err != nil {
		t.Fatal(err)
	}
	b, err := codeAgent(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a, "1749") || !strings.Contains(b, "1749") {
		t.Fatal(a, b)
	}
	if len(c.Calls()) >= len(j.Calls()) {
		t.Fatal(len(c.Calls()), len(j.Calls()))
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
