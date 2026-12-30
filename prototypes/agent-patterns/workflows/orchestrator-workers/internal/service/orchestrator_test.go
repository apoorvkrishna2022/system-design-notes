package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/orchestrator-workers/internal/repository"
)

func job(f *kit.Fake, files repository.Files) Rename {
	return Rename{Model: f, Files: files, From: "old", To: "new"}
}

func TestPlanValidation(t *testing.T) {
	r := job(nil, repository.NewMemory(map[string]string{"a": "old"}))
	for _, bad := range []string{
		"not json", `{"tasks":[]}`, `{"tasks":[{"file":"../etc/passwd","instruction":"x"}]}`,
		`{"tasks":[{"file":"a","instruction":"x"},{"file":"a","instruction":"x"}]}`,
		`{"tasks":[{"file":"a","instruction":"x","cmd":"rm"}]}`,
	} {
		if _, err := r.check(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestNothingCommittedWhenOneWorkerFails(t *testing.T) {
	files := repository.NewMemory(map[string]string{"a": "old", "b": "old"})
	f := kit.NewFake().
		On("orchestrator", kit.Say(`{"tasks":[{"file":"a","instruction":"x"},{"file":"b","instruction":"x"}]}`)).
		On("worker:a", kit.Say("new")).
		On("worker:b", kit.Say("old"), kit.Say("old"))
	_, err := job(f, files).Run(context.Background())
	if !errors.Is(err, ErrNotDone) {
		t.Fatal(err)
	}
	if got, _ := files.Read("a"); got != "old" {
		t.Fatal("partial commit")
	}
}

func TestSuccessCommits(t *testing.T) {
	files := repository.NewMemory(map[string]string{"a": "old"})
	f := kit.NewFake().
		On("orchestrator", kit.Say(`{"tasks":[{"file":"a","instruction":"x"}]}`), kit.Say("done")).
		On("worker:a", kit.Say("new"))
	if _, err := job(f, files).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, _ := files.Read("a"); got != "new" {
		t.Fatal(got)
	}
}
