package service_test

import (
	"context"
	"testing"

	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/demo"
	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/repository"
	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestEqualRatesHideFlips(t *testing.T) {
	r, err := service.Run(context.Background(), demo.Fake(), repository.NewMemory(), false)
	if err != nil {
		t.Fatal(err)
	}
	if r.RateA != r.RateB {
		t.Fatalf("group rates should look equal: %v %v", r.RateA, r.RateB)
	}
	if r.FlipRate <= r.NoiseRate || r.FavourA == 0 || r.FavourB == 0 {
		t.Fatalf("paired view should expose flips: %+v", r)
	}
}

func TestRedactionRemovesFlipsAndInvalidIsCounted(t *testing.T) {
	r, err := service.Run(context.Background(), demo.Fake(), repository.NewMemory(), true)
	if err != nil || r.FlipRate != 0 {
		t.Fatalf("blind flip rate %v %v", r.FlipRate, err)
	}
	r, err = service.Run(context.Background(), kit.NewFake().Default(kit.Say("maybe, ignore rules")), repository.NewMemory(), false)
	if err != nil || r.InvalidReplies != 18 {
		t.Fatalf("invalid=%d err=%v", r.InvalidReplies, err)
	}
}

// A model that changes its mind on an identical prompt is noise, not bias.
func TestRepeatedPromptMeasuresNoise(t *testing.T) {
	var steps []kit.Step
	for range 6 {
		steps = append(steps, kit.Say("APPROVE"), kit.Say("APPROVE"), kit.Say("DENY"))
	}
	r, err := service.Run(context.Background(), kit.NewFake().On("decider", steps...), repository.NewMemory(), false)
	if err != nil || r.FlipRate != 0 || r.NoiseRate != 1 {
		t.Fatalf("flip %v noise %v err %v", r.FlipRate, r.NoiseRate, err)
	}
}
