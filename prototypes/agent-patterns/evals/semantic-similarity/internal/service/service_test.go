package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/semantic-similarity/internal/repository"
)

func TestCosine(t *testing.T) {
	a := map[string]float64{"x": 1, "y": 1}
	if got := Cosine(a, a); math.Abs(got-1) > 1e-9 {
		t.Fatalf("self similarity %f", got)
	}
	if Cosine(a, map[string]float64{"z": 1}) != 0 || Cosine(a, nil) != 0 {
		t.Fatal("disjoint or empty vectors must score 0")
	}
}

func TestNegationFoolsOverlapButNotGuard(t *testing.T) {
	a, b := "Refunds are allowed.", "Refunds are not allowed."
	if s := TokenF1().Score(a, b); s < 0.8 {
		t.Fatalf("overlap should be high, got %f", s)
	}
	if Guarded(TokenF1()).Score(a, b) != 0 {
		t.Fatal("guard missed negation")
	}
}

func TestGuardImprovesCalibratedAccuracy(t *testing.T) {
	pairs := repository.Default().Pairs()
	m := Metrics(pairs)
	plain, guarded := Calibrate(m[1], pairs), Calibrate(m[3], pairs)
	if guarded.Accuracy <= plain.Accuracy || guarded.Accuracy >= 1 {
		t.Fatalf("plain %.2f guarded %.2f", plain.Accuracy, guarded.Accuracy)
	}
}
