package service_test

import (
	"context"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/self-correction/internal/demo"
	"prototypes/agent-patterns/evals/self-correction/internal/domain"
	"prototypes/agent-patterns/evals/self-correction/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestArms(t *testing.T) {
	problems := demo.Problems()
	got := map[domain.Feedback]service.Summary{}
	for _, f := range []domain.Feedback{domain.NoRevision, domain.Intrinsic, domain.External, domain.Oracle} {
		os, err := service.Run(context.Background(), demo.Solver(problems), f, problems)
		if err != nil {
			t.Fatal(err)
		}
		got[f] = service.Summarise(os)
	}
	before := got[domain.NoRevision].Before
	for f, s := range got {
		if s.Before != before {
			t.Errorf("%s does not start from the same first answers", f)
		}
	}
	if s := got[domain.Intrinsic]; s.Fixed != 2 || s.Broke != 2 {
		t.Errorf("intrinsic %+v", s)
	}
	if s := got[domain.Oracle]; s.Fixed != 2 || s.Broke != 0 {
		t.Errorf("oracle %+v", s)
	}
	if s := got[domain.External]; s.Fixed != 3 || s.Broke != 0 || s.After == s.N {
		t.Errorf("external %+v: the partial checker must miss problem 4", s)
	}
}

func TestRevisionsAreBounded(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("banana"))
	os, err := service.Run(context.Background(), fake, domain.External, demo.Problems()[:1])
	if err != nil || os[0].Calls != service.MaxRevisions+1 || os[0].FinalRight {
		t.Fatal(os, err)
	}
}

func TestMcNemar(t *testing.T) {
	for _, c := range []struct {
		a, b int
		want float64
	}{{0, 0, 1}, {2, 2, 1}, {5, 0, 0.0625}, {8, 1, 0.0390625}} {
		if got := service.McNemar(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("McNemar(%d,%d)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}
