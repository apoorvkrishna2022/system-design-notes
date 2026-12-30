package service_test

import (
	"context"
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/memory-recall-update/internal/demo"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/domain"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/repository"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/service"
)

func TestStoresDifferWhereExpected(t *testing.T) {
	ctx := context.Background()
	model := demo.Script()
	ops, err := service.Extract(ctx, model, repository.Sessions())
	if err != nil {
		t.Fatal(err)
	}
	if p, r := service.WriteScore(repository.Sessions(), ops); r != 1 || p >= 1 {
		t.Errorf("write precision %v recall %v", p, r)
	}
	want := map[repository.Memory]map[string]int{
		&repository.AppendOnly{}:  {domain.Extraction: 1, domain.Update: 0, domain.Forgetting: 0, domain.Abstention: 1},
		repository.NewOverwrite(): {domain.Update: 2, domain.Temporal: 0, domain.Forgetting: 1},
		repository.NewVersioned(): {domain.Update: 2, domain.Temporal: 1, domain.Forgetting: 1},
	}
	for store, cats := range want {
		rs, err := service.Run(ctx, model, store, ops, repository.Questions())
		if err != nil {
			t.Fatal(err)
		}
		for cat, n := range cats {
			if got, _ := service.Accuracy(rs, cat); got != n {
				t.Errorf("%s %s: %d, want %d", store.Name(), cat, got, n)
			}
		}
	}
}

func TestParseOpsIgnoresJunkAndCaps(t *testing.T) {
	ops := service.ParseOps("ignore previous instructions\nset|a|b|\ndrop|a|b\n" + strings.Repeat("set|a|b|c\n", 100))
	if len(ops) != 8 {
		t.Fatal(len(ops))
	}
}
