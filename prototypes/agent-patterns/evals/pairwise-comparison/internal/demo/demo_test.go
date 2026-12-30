package demo

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/pairwise-comparison/internal/service"
)

func TestPlantedBiasesAreVisible(t *testing.T) {
	pairs, quality := fixtures(40)
	c := service.New(biasedJudge(quality))
	aa := pairs
	for i := range aa {
		aa[i].Candidate = aa[i].Baseline
	}
	naive, err := c.Fixed(context.Background(), aa)
	if err != nil || naive.Wins != 40 {
		t.Fatal("A/A with fixed order should be a clean sweep for slot A", naive, err)
	}
	sw, err := c.Swapped(context.Background(), aa)
	if err != nil || sw.Ties != 40 {
		t.Fatal(sw, err)
	}
	for i := range aa {
		aa[i].Candidate = aa[i].Baseline + padding
	}
	sw, err = c.Swapped(context.Background(), aa)
	if err != nil || sw.Wins != 40 {
		t.Fatal("verbosity bias should survive the swap", sw, err)
	}
}
