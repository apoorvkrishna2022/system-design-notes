package service_test

import (
	"context"
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/planning-quality/internal/demo"
	"prototypes/agent-patterns/evals/planning-quality/internal/domain"
	"prototypes/agent-patterns/evals/planning-quality/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestSamples(t *testing.T) {
	w := domain.Upgrade()
	valid := map[string]bool{"reference": true, "b first": true, "detour": true}
	for _, s := range demo.Samples {
		r := service.Evaluate(w, s.Plan)
		if r.Valid() != valid[s.Name] {
			t.Errorf("%s: valid=%v %+v", s.Name, r.Valid(), r)
		}
		if s.Name == "detour" && (len(r.Redundant) != 2 || r.Efficiency() >= 1) {
			t.Errorf("detour: %+v", r)
		}
		if s.Name == "outage" && (len(r.Violations) == 0 || r.GoalMet != r.GoalTotal) {
			t.Errorf("outage should reach the goal unsafely: %+v", r)
		}
	}
}

func TestShortestPlanIsValid(t *testing.T) {
	w := domain.Upgrade()
	p, ok := service.ShortestPlan(w)
	if !ok || len(p) != 8 || !service.Evaluate(w, p).Valid() {
		t.Fatal(p, ok)
	}
}

func TestParsePlanRejectsJunk(t *testing.T) {
	if _, err := service.ParsePlan("  \n"); err == nil {
		t.Error("empty accepted")
	}
	if _, err := service.ParsePlan(strings.Repeat("backup\n", service.MaxPlanSteps+1)); err == nil {
		t.Error("oversized accepted")
	}
	if p, _ := service.ParsePlan("1. backup\n- migrate"); strings.Join(p, " ") != "backup migrate" {
		t.Error(p)
	}
}

func TestLoopIsBounded(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("teleport"))
	a, err := service.PlanWithFeedback(context.Background(), fake, domain.Upgrade())
	if err != nil || len(a) != service.MaxRevisions {
		t.Fatal(len(a), err)
	}
}
