package service

import (
	"context"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/drift-detection/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestKS(t *testing.T) {
	a := []float64{1, 2, 3, 4}
	if d, _ := KS(a, a); d != 0 {
		t.Fatal(d)
	}
	if d, _ := KS(a, []float64{10, 11}); math.Abs(d-1) > 1e-9 {
		t.Fatal(d)
	}
}

func TestPSI(t *testing.T) {
	a := []string{"x", "x", "y", "y"}
	if v := PSICategorical(a, a); math.Abs(v) > 1e-9 {
		t.Fatal(v)
	}
	if v := PSICategorical(a, []string{"z", "z", "z", "z"}); v < 0.25 {
		t.Fatal(v)
	}
}

func TestProbe(t *testing.T) {
	m := kit.NewFake(kit.Say(" 42 "), kit.Say("43"))
	got, err := Probe(context.Background(), m, []domain.Probe{{Baseline: "42"}, {Baseline: "42"}})
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
}

// Tied values must be consumed together, or identical samples look different.
func TestKSTies(t *testing.T) {
	if d, _ := KS([]float64{1, 1, 1, 1}, []float64{1, 1}); d != 0 {
		t.Fatal(d)
	}
}
