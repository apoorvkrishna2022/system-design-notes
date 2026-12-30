package main

import (
	"context"
	"io"
	"slices"
	"testing"
)

func TestFusion(t *testing.T) {
	r, err := run(context.Background(), io.Discard, fake())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Variants) != 1+maxVariants {
		t.Errorf("variants not capped or deduped: %q", r.Variants)
	}
	if slices.Contains(r.Single, "kb-warranty") || r.Fused[0] != "kb-warranty" {
		t.Errorf("%+v", r)
	}
}
