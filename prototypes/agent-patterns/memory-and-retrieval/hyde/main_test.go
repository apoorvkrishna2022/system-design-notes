package main

import (
	"context"
	"io"
	"slices"
	"testing"
)

func TestHyDE(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if r[0].Direct[0] == "kb-noise" || r[0].Hypothetical[0] != "kb-noise" {
		t.Errorf("hyde should fix the miss: %+v", r[0])
	}
	if r[1].Hypothetical[0] == "kb-wifi" || !slices.Contains(r[1].Fused[:2], "kb-wifi") {
		t.Errorf("fusion should rescue a bad guess: %+v", r[1])
	}
}
