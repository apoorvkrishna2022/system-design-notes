package main

import (
	"context"
	"io"
	"strings"
	"testing"

	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

func TestRAG(t *testing.T) {
	a, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a[0].Text, "[kb-err4012]") || a[0].Rejected {
		t.Fatalf("grounded answer: %+v", a[0])
	}
	if !a[1].Rejected {
		t.Fatalf("invented citation accepted: %+v", a[1])
	}
	if a[2].Text != script.NotFound || len(a[2].Retrieved) != 0 {
		t.Fatalf("should abstain: %+v", a[2])
	}
}
