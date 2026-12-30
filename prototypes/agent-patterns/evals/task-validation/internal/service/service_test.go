package service_test

import (
	"context"
	"slices"
	"testing"

	"prototypes/agent-patterns/evals/task-validation/internal/demo"
	"prototypes/agent-patterns/evals/task-validation/internal/repository"
	"prototypes/agent-patterns/evals/task-validation/internal/service"
)

func TestAudit(t *testing.T) {
	var ids []string
	for _, f := range service.Audit(repository.NewMemory()) {
		ids = append(ids, f.TaskID)
	}
	if got := slices.Compact(ids); !slices.Equal(got, []string{"strict", "lenient", "vague"}) {
		t.Fatal(got)
	}
}

func TestDefectsDistortRates(t *testing.T) {
	r, err := service.Trials(context.Background(), demo.Fake(), repository.NewMemory(), 2)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, x := range r {
		got[x.ID] = x.Passed
	}
	if got["strict"] != 0 || got["lenient"] != 2 || got["unstated"] != 0 {
		t.Fatal(got)
	}
}
