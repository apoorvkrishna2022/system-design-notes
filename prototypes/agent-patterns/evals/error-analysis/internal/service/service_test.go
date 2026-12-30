package service

import (
	"context"
	"slices"
	"testing"

	"prototypes/agent-patterns/evals/error-analysis/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestAnalyseRanksByRisk(t *testing.T) {
	tax := []domain.Category{{Name: "a"}, {Name: "b"}}
	m := kit.NewFake(kit.Say("a"), kit.Say("a"), kit.Say("B "), kit.Say("zzz"))
	rows, err := Analyse(context.Background(), m, tax, []domain.Trace{
		{ID: 1, Note: "x", Severity: 1}, {ID: 2, Note: "x", Severity: 1}, {ID: 3}, {ID: 4, Note: "x", Severity: 5}, {ID: 6, Note: "x", Severity: 1},
	})
	if err != nil || len(rows) != 3 || rows[0].Category != "b" || rows[1].Count != 2 || rows[2].Category != Other {
		t.Fatal(rows, err)
	}
	if got := Discovery(rows, 6, 3); !slices.Equal(got, []int{1, 2}) {
		t.Fatal(got)
	}
}
