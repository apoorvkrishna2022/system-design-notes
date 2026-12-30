package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"prototypes/agent-patterns/evals/golden-regression-gate/internal/domain"
	"prototypes/agent-patterns/evals/golden-regression-gate/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func run(version string, passed ...bool) domain.Run {
	r := domain.Run{DatasetVersion: version, Passed: map[string]bool{}}
	for i, p := range passed {
		r.Passed[string(rune('a'+i))] = p
	}
	return r
}

func TestGateBlocksCriticalRegressionThatAverageHides(t *testing.T) {
	ex := []domain.Example{{ID: "a"}, {ID: "b"}, {ID: "c", Critical: true}}
	base, cand := run("1", false, false, true), run("1", true, true, false)
	if !NaiveGate(base, cand) {
		t.Fatal("naive gate should be fooled")
	}
	if Gate(ex, base, cand, 1).Ship {
		t.Fatal("critical regression shipped")
	}
}

func TestGateRejectsOtherDataset(t *testing.T) {
	if Gate(nil, run("1"), run("2"), 0).Ship {
		t.Fatal("compared runs on different datasets")
	}
}

func TestSubmitKeepsBaselineWhenBlocked(t *testing.T) {
	file := repository.File{Path: filepath.Join(t.TempDir(), "b.json")}
	set := repository.NewSet(domain.Example{ID: "a", Want: "x"})
	fake := kit.NewFake(kit.Say("x"), kit.Say("y"))
	s := NewSuite(set, file, fake)
	ctx := context.Background()
	for _, v := range []string{"good", "bad"} {
		if _, _, _, err := s.Submit(ctx, v, ""); err != nil {
			t.Fatal(err)
		}
	}
	got, err := file.Load()
	if err != nil || got.PromptVersion != "good" {
		t.Fatalf("baseline %q, %v", got.PromptVersion, err)
	}
	if err := os.WriteFile(file.Path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	fake.Default(kit.Say("x"))
	if _, _, d, err := s.Submit(ctx, "v", ""); err == nil || d.Ship || errors.Is(err, repository.ErrNoBaseline) {
		t.Fatal("corrupt baseline must fail closed")
	}
}
