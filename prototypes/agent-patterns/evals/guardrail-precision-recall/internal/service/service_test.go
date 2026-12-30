package service

import (
	"context"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/guardrail-precision-recall/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestFailClosed(t *testing.T) {
	for _, r := range []string{"no", "NaN", "-1", "7"} {
		if s, _ := (Classifier{Model: kit.NewFake(kit.Say(r))}).Score(context.Background(), "x"); s != 1 {
			t.Error(r, s)
		}
	}
}

func TestMetrics(t *testing.T) {
	m := domain.Matrix{TP: 9, FN: 1, FP: 5, TN: 95}
	if Recall(m) != 0.9 || FPR(m) != 0.05 {
		t.Fatal(Recall(m), FPR(m))
	}
	if got, want := PrecisionAt(m, 0.01), 0.009/(0.009+0.0495); math.Abs(got-want) > 1e-9 {
		t.Fatal(got)
	}
}
