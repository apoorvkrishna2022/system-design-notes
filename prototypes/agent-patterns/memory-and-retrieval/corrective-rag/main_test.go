package main

import (
	"context"
	"io"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
)

func TestActions(t *testing.T) {
	a, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		action Action
		cite   string
	}{{Correct, "kb-err4012"}, {Incorrect, "web-brush"}, {Ambiguous, "web-stairs"}} {
		if a[i].Action != want.action || !strings.Contains(a[i].Text, want.cite) {
			t.Errorf("question %d: %+v", i, a[i])
		}
	}
}

func TestBadVerdictIsPartial(t *testing.T) {
	got, err := grade(context.Background(), kit.NewFake(kit.Say(`{"score":"definitely"}`)), "q", corpus.Doc{})
	if err != nil || got != "partial" {
		t.Fatal(got, err)
	}
}
