package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAgenticRAG(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Answer, "[cat-bp2]") {
		t.Fatalf("second hop missing: %q", r.Answer)
	}
	if !errors.Is(r.StuckErr, errStuck) {
		t.Fatalf("loop not stopped: %v", r.StuckErr)
	}
}
