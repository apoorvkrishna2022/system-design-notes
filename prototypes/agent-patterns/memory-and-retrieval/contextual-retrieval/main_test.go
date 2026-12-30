package main

import (
	"context"
	"io"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestContextFixesAmbiguousChunk(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r.Plain == "c2" || r.Contextual != "c2" {
		t.Fatalf("%+v", r)
	}
}

func TestEmptyContextFallsBack(t *testing.T) {
	got, err := contextualize(context.Background(), kit.NewFake(kit.Say("  ")), chunks()[0])
	if err != nil || got != "Dusty Mini manual." {
		t.Fatal(got, err)
	}
}
