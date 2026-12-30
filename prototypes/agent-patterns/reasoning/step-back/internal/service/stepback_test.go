package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/step-back/internal/domain"
	"prototypes/agent-patterns/reasoning/step-back/internal/repository"
)

var q = domain.Question{Text: "q", Changes: map[string]float64{"T": 2, "V": 8}}

func TestInapplicablePrincipleRejectedAndRightOneReachesPrompt(t *testing.T) {
	fake := kit.NewFake(kit.Say("Principle: boyle"), kit.Say("Principle: ideal-gas"), kit.Say("Factor: 0.25"))
	res, err := New(fake, repository.Default(), nil).StepBack(context.Background(), q)
	if err != nil || res.Principle != "ideal-gas" || !res.Consistent {
		t.Fatal(res, err)
	}
	if !strings.Contains(fake.Calls()[2].System, "P = nRT/V") {
		t.Fatal("principle missing from apply prompt")
	}
}

func TestInconsistentApplicationIsFlagged(t *testing.T) {
	fake := kit.NewFake(kit.Say("Principle: ideal-gas"), kit.Say("Factor: 4"))
	res, err := New(fake, repository.Default(), nil).StepBack(context.Background(), q)
	if err != nil || res.Consistent {
		t.Fatal(res, err)
	}
}

func TestBounded(t *testing.T) {
	fake := kit.NewFake().Default(kit.Say("Principle: magic"))
	_, err := New(fake, repository.Default(), nil).StepBack(context.Background(), q)
	if !errors.Is(err, ErrNoPrinciple) || len(fake.Calls()) != 3 {
		t.Fatal(err, len(fake.Calls()))
	}
}
