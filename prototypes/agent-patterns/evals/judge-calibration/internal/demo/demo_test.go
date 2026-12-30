package demo

import (
	"context"
	"flag"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-calibration/internal/repository"
	"prototypes/agent-patterns/evals/judge-calibration/internal/service"
)

func TestSplitsAreDisjointStratifiedAndNotLeaked(t *testing.T) {
	s := repository.NewMemory(dataset(400, 1)).Splits(42)
	seen := map[string]bool{}
	for i, part := range [][]int{{len(s.Train), 80}, {len(s.Dev), 160}, {len(s.Test), 160}} {
		if part[0] != part[1] {
			t.Errorf("split %d has %d items", i, part[0])
		}
	}
	for _, it := range append(append(append(s.Train[:0:0], s.Train...), s.Dev...), s.Test...) {
		if seen[it.ID] {
			t.Fatal("duplicate across splits:", it.ID)
		}
		seen[it.ID] = true
	}
	p := service.NewJudge("v2", v2, scriptedJudge(), fewShot(s.Train)).System()
	for _, it := range append(s.Test, s.Dev...) {
		if strings.Contains(p, it.Output) {
			t.Fatal("held-out item leaked into the prompt:", it.ID)
		}
	}
}

func TestStoryPicksTheFixedPrompt(t *testing.T) {
	var out strings.Builder
	if err := Run(context.Background(), &out, kit.AddFlags(flag.NewFlagSet("t", flag.ContinueOnError))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "freeze v3") {
		t.Error("expected v3 to win on dev:\n" + out.String())
	}
}
