package service_test

import (
	"context"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/confidence-calibration/internal/demo"
	"prototypes/agent-patterns/evals/confidence-calibration/internal/domain"
	"prototypes/agent-patterns/evals/confidence-calibration/internal/repository"
	"prototypes/agent-patterns/evals/confidence-calibration/internal/service"
)

func TestMetricsByHand(t *testing.T) {
	p := []domain.Prediction{{Confidence: 1, Correct: true}, {Confidence: 1, Correct: false}}
	if math.Abs(service.ECE(p)-0.5) > 1e-9 || math.Abs(service.Brier(p)-0.5) > 1e-9 {
		t.Fatal(service.ECE(p), service.Brier(p))
	}
	for _, s := range []string{"5", "5|2", "5|NaN", "5|x"} {
		if _, _, ok := service.Parse(s); ok {
			t.Error("accepted", s)
		}
	}
}

func TestRecalibrationAndThreshold(t *testing.T) {
	m, repo := demo.Fake(), repository.NewMemory()
	fit, _, err := service.Collect(context.Background(), m, repo.Calibration())
	if err != nil {
		t.Fatal(err)
	}
	test, _, _ := service.Collect(context.Background(), m, repo.Test())
	if service.ECE(service.Recalibrate(fit, test)) >= service.ECE(test) {
		t.Fatal("recalibration did not help")
	}
	th, ok := service.Choose(fit, 0.10)
	if _, risk := service.AtThreshold(test, th); !ok || risk > 0.10 {
		t.Fatal(th, ok, risk)
	}
}
