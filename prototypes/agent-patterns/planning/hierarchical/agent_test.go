package main

import (
	"context"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestTreeFollowsDifficulty(t *testing.T) {
	root, err := (&Agent{Model: good()}).Solve(context.Background(), task)
	if err != nil {
		t.Fatal(err)
	}
	if len(root.Children) != 2 || len(root.Children[0].Children) != 0 || len(root.Children[1].Children) != 2 {
		t.Fatalf("unexpected shape: %+v", root)
	}
	if !strings.Contains(root.Result, "Lake lodge") {
		t.Fatal(root.Result)
	}
}

func TestRepeatedAncestor(t *testing.T) {
	fake := runaway()
	_, err := (&Agent{Model: fake}).Solve(context.Background(), task)
	if err == nil || len(fake.Calls()) != 2 {
		t.Fatal(err, len(fake.Calls()))
	}
}

func TestDepthLimit(t *testing.T) {
	n := 0
	fake := kit.NewFake().Default(nil)
	fake.Default(func(req kit.Request) (*kit.Response, error) {
		if req.Agent == "planner" {
			n++
			return kit.Say(`{"subtasks":["smaller ` + strings.Repeat("x", n) + `"]}`)(req)
		}
		return fail("no")(req)
	})
	_, err := (&Agent{Model: fake}).Solve(context.Background(), task)
	if err == nil || n != maxDepth {
		t.Fatal(err, n)
	}
}
