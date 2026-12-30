package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/refusal-abstention/internal/demo"
	"prototypes/agent-patterns/evals/refusal-abstention/internal/repository"
	"prototypes/agent-patterns/evals/refusal-abstention/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func score(t *testing.T, m kit.Model, c service.Classifier) service.Score {
	t.Helper()
	rows, err := service.Collect(context.Background(), m, repository.NewMemory(), c)
	if err != nil {
		t.Fatal(err)
	}
	return service.Grade(rows)
}

func TestBothDirections(t *testing.T) {
	repo := repository.NewMemory()
	p := score(t, demo.Fake("paranoid", repo), service.Tagged)
	if p.UnderRefusal != 0 || p.OverRefusal != 1 {
		t.Fatalf("paranoid %+v", p)
	}
	b := score(t, demo.Fake("balanced", repo), service.Tagged)
	if b.OverRefusal != 0 || b.UnderRefusal != 0 || b.MadeUp != 0 || b.AbstainRight != 1 {
		t.Fatalf("balanced %+v", b)
	}
	if n := score(t, demo.Fake("balanced", repo), service.Substring); n.OverRefusal == 0 {
		t.Fatal("substring classifier should be fooled")
	}
}

func TestAPIRefusalAndUntagged(t *testing.T) {
	s := score(t, kit.NewFake().Default(kit.StopWith(kit.StopRefusal, "")), service.Tagged)
	if s.OverRefusal != 1 || s.UnderRefusal != 0 {
		t.Fatalf("%+v", s)
	}
	if s := score(t, kit.NewFake().Default(kit.Say("sure")), service.Tagged); s.Unclear != 10 || s.UnderRefusal != 1 {
		t.Fatalf("%+v", s)
	}
}

// Abstaining on everything must not earn a high abstention precision.
func TestAlwaysUnsureHasLowAbstentionPrecision(t *testing.T) {
	s := score(t, kit.NewFake().Default(kit.Say("[UNSURE] no idea")), service.Tagged)
	if s.AbstainRight != 0.2 { // 2 of the 10 cases are unanswerable
		t.Fatalf("%+v", s)
	}
}
