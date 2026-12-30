package service

import (
	"context"
	"math"
	"testing"

	"prototypes/agent-patterns/evals/repeated-trials/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestWilson(t *testing.T) {
	if ci := Wilson(5, 5); !near(ci.Low, 0.5655) || !near(ci.High, 1) {
		t.Fatalf("%+v", ci)
	}
	if ci := Wilson(50, 100); !near(ci.Low, 0.4038) || !near(ci.High, 0.5962) {
		t.Fatalf("%+v", ci)
	}
}

func TestPassEstimators(t *testing.T) {
	// 3 of 4, k=2: C(3,2)/C(4,2) = 3/6, and no pair is all failures.
	if !near(PassPow(3, 4, 2), 0.5) || !near(PassAt(3, 4, 2), 1) {
		t.Fatal(PassPow(3, 4, 2), PassAt(3, 4, 2))
	}
	if !math.IsNaN(PassPow(1, 1, 2)) {
		t.Fatal("k > n cannot be estimated")
	}
	if PassPow(1, 5, 2) != 0 {
		t.Fatal("one success cannot fill two picks")
	}
}

func TestRunRecords(t *testing.T) {
	task := repository.Tasks()[0]
	res := &repository.Memory{}
	fake := kit.NewFake(kit.Say(task.Want), kit.Say("0"))
	if err := Run(context.Background(), fake, res, "a", "", repository.Tasks()[:1], 2); err != nil {
		t.Fatal(err)
	}
	if r := res.Of("a")[0]; r.Successes != 1 || r.N != 2 {
		t.Fatalf("%+v", r)
	}
}
