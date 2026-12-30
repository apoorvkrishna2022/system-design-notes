package main

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestCheck(t *testing.T) {
	if err := supportGraph(nil).Check(); err != nil {
		t.Fatal(err)
	}
	g := supportGraph(nil)
	delete(g.Edges, "review")
	if g.Check() == nil {
		t.Fatal("missing edge accepted")
	}
	g = supportGraph(nil)
	g.Nodes["orphan"] = g.Nodes["escalate"]
	if g.Check() == nil {
		t.Fatal("orphan accepted")
	}
}

func TestEscalatesAfterMaxRevisions(t *testing.T) {
	f := kit.NewFake().On("classifier", kit.Say("billing")).Default(kit.Say("no"))
	tk := Ticket{Text: "x"}
	path, err := supportGraph(f).Run(context.Background(), &tk, 20)
	if err != nil || tk.Revision != maxRevisions || !slices.Contains(path, "escalate") {
		t.Fatal(path, tk, err)
	}
}

func TestStepLimit(t *testing.T) {
	g := &Graph[int]{Start: "a",
		Nodes: map[string]Node[int]{"a": func(_ context.Context, n *int) error { *n++; return nil }},
		Edges: map[string]Edge[int]{"a": {[]string{"a", End}, func(*int) string { return "a" }}}}
	n := 0
	if _, err := g.Run(context.Background(), &n, 5); !errors.Is(err, ErrStepLimit) || n != 5 {
		t.Fatal(n, err)
	}
}

func TestDemo(t *testing.T) {
	if err := run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
