package main

import (
	"context"
	"io"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/corpus"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

func TestHybridBeatsKeywordOnly(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r.Top1["bm25"] >= r.Top1["hybrid"] || r.Top1["rerank"] < r.Top1["hybrid"] || r.Unknown != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestGarbageRankingKeepsOrder(t *testing.T) {
	cands := search.NewVector(corpus.Handbook().All()).Search("refund", 3)
	got, _, err := rerank(context.Background(), kit.NewFake(kit.Say("no idea")), "refund", cands)
	if err != nil || len(got) != 3 || got[0].Doc.ID != cands[0].Doc.ID {
		t.Fatal(got, err)
	}
}
