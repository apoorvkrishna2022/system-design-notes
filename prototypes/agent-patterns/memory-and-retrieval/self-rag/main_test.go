package main

import (
	"context"
	"io"
	"strings"
	"testing"

	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

func TestSelfRAG(t *testing.T) {
	a, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if a[0].Retrieved || !strings.Contains(a[0].Text, "42") {
		t.Errorf("should not retrieve: %+v", a[0])
	}
	if a[1].Support != "full" || !a[1].Revised || strings.Contains(a[1].Text, "Water") {
		t.Errorf("unsupported claim survived: %+v", a[1])
	}
	if a[2].Text != script.NotFound {
		t.Errorf("should abstain: %+v", a[2])
	}
}
