package service_test

import (
	"context"
	"slices"
	"testing"

	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/demo"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/domain"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/repository"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/service"
)

func TestLifecycle(t *testing.T) {
	for name, repo := range map[string]repository.Suites{"memory": repository.NewMemory(), "file": repository.NewFile(t.TempDir())} {
		var rels []domain.Release
		for _, v := range demo.Versions {
			r, err := service.Evaluate(context.Background(), demo.Fake(v.Skill), repo, v.Name, service.DefaultPolicy)
			if err != nil {
				t.Fatal(name, err)
			}
			rels = append(rels, r)
		}
		if !slices.Equal(rels[1].Graduated, []string{"add"}) {
			t.Fatal(name, "v2 graduates add", rels[1].Graduated)
		}
		if !slices.Equal(rels[2].Blocked, []string{"add"}) || service.Overall(rels[2]) <= service.Overall(rels[1]) {
			t.Fatal(name, "v3 must be blocked although the average rose", rels[2].Blocked)
		}
		if !rels[3].Saturated || !slices.Equal(rels[3].Suspect, []string{"broken"}) {
			t.Fatal(name, "v4", rels[3].Saturated, rels[3].Suspect)
		}
	}
}
