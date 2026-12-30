package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/reflexion/internal/repository"
)

func TestLessonReachesNextTrial(t *testing.T) {
	mem := repository.NewFile(filepath.Join(t.TempDir(), "m.json"), 3)
	fake := kit.NewFake(
		kit.Say(`{"plan":["charge_card"]}`), kit.Say("reserve before charge"),
		kit.Say(`{"plan":["reserve_stock","validate_address","charge_card","print_label","ship"]}`))
	trials, err := Agent{Model: fake, Memory: mem, MaxTrials: 3}.Solve(context.Background(), "t")
	if err != nil || len(trials) != 2 || trials[0].OK || !trials[1].OK {
		t.Fatal(trials, err)
	}
	if !strings.Contains(fake.Calls()[2].Messages[0].Text, "reserve before charge") {
		t.Fatal("lesson not in prompt")
	}
}

func TestGivesUpOnBadPlans(t *testing.T) {
	mem := repository.NewFile(filepath.Join(t.TempDir(), "m.json"), 3)
	fake := kit.NewFake(kit.Say("nope"), kit.Say("l"), kit.Say(`{"plan":["rm_rf"]}`))
	trials, err := Agent{Model: fake, Memory: mem, MaxTrials: 2}.Solve(context.Background(), "t")
	if !errors.Is(err, ErrGaveUp) || !strings.Contains(trials[1].Feedback, "unknown action") {
		t.Fatal(trials, err)
	}
}
