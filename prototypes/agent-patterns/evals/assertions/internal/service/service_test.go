package service

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/assertions/internal/domain"
	"prototypes/agent-patterns/evals/assertions/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestStrictGraders(t *testing.T) {
	exact := domain.Case{Kind: domain.Exact, Want: "no"}
	re := domain.Case{Kind: domain.Regex, Want: `a|b`}
	sch := domain.Case{Kind: domain.Schema}
	for _, tc := range []struct {
		c     domain.Case
		reply string
		want  bool
	}{
		{exact, " No. ", true},
		{exact, "not sure", false},
		{re, "b", true},
		{re, "ab", false},
		{sch, `{"order_id":"x","total":1}`, true},
		{sch, `{"order_id":"x","total":"1"}`, false},
		{sch, `{"order_id":"x","total":1,"extra":1}`, false},
		{sch, `{"order_id":"x","total":1} trailing`, false},
		{domain.Case{Kind: "typo"}, "anything", false},
	} {
		if got := Strict(tc.c, tc.reply).Pass; got != tc.want {
			t.Errorf("%s %q: got %t", tc.c.Kind, tc.reply, got)
		}
	}
}

func TestNaiveIsFooled(t *testing.T) {
	if !Naive(domain.Case{Kind: domain.Exact, Want: "no"}, "I do not know").Pass {
		t.Fatal("substring check should be fooled by 'not'")
	}
}

func TestRunnerStopsOnModelError(t *testing.T) {
	fake := kit.NewFake(kit.StopWith(kit.StopMaxTokens, "Par"))
	if _, err := NewRunner(repository.Default(), fake).Run(context.Background()); err == nil {
		t.Fatal("a truncated reply must not be graded")
	}
}
