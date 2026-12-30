package main

import (
	"context"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

func TestRoutes(t *testing.T) {
	a, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if a[0].Final != None || a[0].Calls != 2 || a[1].Final != Single || a[1].Calls != 2 {
		t.Errorf("cheap routes: %+v %+v", a[0], a[1])
	}
	if a[2].Route != Single || a[2].Final != Multi || !strings.Contains(a[2].Text, "cat-bp2") {
		t.Errorf("escalation: %+v", a[2])
	}
}

func TestEndlessSearchIsBounded(t *testing.T) {
	f := kit.NewFake(kit.Say("multi")).Default(kit.Say("SEARCH: more"))
	a, err := ask(context.Background(), f, search.NewBM25(corpus.Catalog().All()), "q")
	if err != nil || len(f.Calls()) != 1+maxHops {
		t.Fatal(a, err, len(f.Calls()))
	}
}
