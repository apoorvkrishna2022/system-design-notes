package service

import (
	"context"
	"math"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-calibration/internal/domain"
)

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("%s = %.4f, want %.4f", name, got, want)
	}
}

func TestKnownConfusion(t *testing.T) {
	m := Score(domain.Confusion{TP: 20, FP: 5, FN: 10, TN: 65})
	near(t, "accuracy", m.Accuracy, 0.85)
	near(t, "precision", m.Precision, 0.8)
	near(t, "recall", m.Recall, 2.0/3)
	near(t, "tnr", m.TNR, 65.0/70)
	near(t, "kappa", m.Kappa, (0.85-0.6)/0.4) // chance = .25*.3 + .75*.7 = .6
}

func TestAlwaysPassHasZeroKappa(t *testing.T) {
	m := Score(domain.Confusion{FN: 10, TN: 90})
	near(t, "accuracy", m.Accuracy, 0.9)
	near(t, "kappa", m.Kappa, 0)
	if !math.IsNaN(m.Precision) {
		t.Error("precision with nothing flagged must be undefined")
	}
}

func TestWilson(t *testing.T) {
	lo, hi := Wilson(0, 10)
	near(t, "lo", lo, 0)
	near(t, "hi", hi, 0.2775)
}

func TestCorrect(t *testing.T) {
	got, err := Correct(0.2*0.8+0.8*0.1, 0.8, 0.9)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "true rate", got, 0.2)
	if _, err := Correct(0, 0, 1); err == nil {
		t.Error("a judge that never flags cannot be corrected")
	}
}

func TestMissingFieldIsInvalid(t *testing.T) {
	j := NewJudge("j", "x", kit.NewFake().Default(kit.Say(`{}`)), nil)
	c, err := j.Evaluate(context.Background(), []domain.Item{{ID: "1", Defect: true}})
	if err != nil || c.Invalid != 1 || c.FN != 0 {
		t.Fatal(c, err)
	}
}

// With TPR close to FPR the correction divides by almost nothing: refuse.
func TestCorrectRefusesANearChanceJudge(t *testing.T) {
	if rate, err := Correct(0.5, 0.52, 0.50); err == nil {
		t.Fatalf("got %v, want an error", rate)
	}
}
