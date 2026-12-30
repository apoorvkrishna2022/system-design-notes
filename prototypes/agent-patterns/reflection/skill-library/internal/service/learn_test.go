package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/skill-library/internal/domain"
	"prototypes/agent-patterns/reflection/skill-library/internal/repository"
)

func TestOnlyVerifiedSkillsAreKeptAndReused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	lib, err := repository.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	task := domain.Task{Description: "lower text", Examples: []domain.Example{{In: "A", Out: "a"}}}
	fake := kit.NewFake(
		kit.Say(`{"name":"lower_it","description":"lower text","steps":["trim"]}`),
		kit.Say(`{"name":"lower_it","description":"lower text","steps":["lowercase"]}`),
		kit.Say(`{"name":"lower_two","description":"lower text","steps":["lower_it"]}`))
	l := Learner{Model: fake, Library: lib, MaxAttempts: 3}
	if a, err := l.Learn(context.Background(), task); err != nil || len(a) != 2 || a[0].Error == "" {
		t.Fatal(a, err)
	}
	if l.Library, err = repository.Open(path); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Learn(context.Background(), task); err != nil || len(l.Library.All()) != 2 {
		t.Fatal(err)
	}
	if !strings.Contains(fake.Calls()[2].Messages[0].Text, "- lower_it: lower text") {
		t.Fatal("earlier skill not retrieved")
	}
	if err := l.Library.Save(domain.Skill{Name: "lower_it"}); !errors.Is(err, repository.ErrExists) {
		t.Fatal(err)
	}
}

func TestRecursionIsBounded(t *testing.T) {
	lib, _ := repository.Open(filepath.Join(t.TempDir(), "s.json"))
	if err := lib.Save(domain.Skill{Name: "loop", Steps: []string{"loop", "loop"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := apply(lib, []string{"loop"}, "x", 0, new(int)); err == nil {
		t.Fatal("no limit")
	}
}
