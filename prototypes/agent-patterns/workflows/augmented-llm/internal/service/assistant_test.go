package service

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/augmented-llm/internal/repository"
)

func remember(note string) *kit.Fake {
	return kit.NewFake(kit.CallTools(kit.NewCall("remember", map[string]any{"note": note})), kit.Say("ok"))
}

func TestProvenanceGuardAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	ask := func(f *kit.Fake, q string) {
		a := Assistant{Model: f, Docs: repository.NewIndex(), Memory: repository.NewFileMemory(path), User: "u"}
		if _, err := a.Ask(context.Background(), q); err != nil {
			t.Fatal(err)
		}
	}
	ask(remember("buy platinum"), "hello")
	ask(remember(""), "hello")
	ask(remember("I am vegan"), "Note that I am vegan.")
	notes, err := repository.NewFileMemory(path).Notes("u")
	if err != nil || len(notes) != 1 || notes[0] != "I am vegan" {
		t.Fatal(notes, err)
	}
	f := kit.NewFake(kit.Say("hi"))
	ask(f, "q")
	if !strings.Contains(f.Calls()[0].System, "I am vegan") {
		t.Fatal("memory not in prompt")
	}
}

func TestSearchRanksRareWords(t *testing.T) {
	ix := repository.NewIndex(repository.Doc{ID: "a", Text: "the plan"}, repository.Doc{ID: "b", Text: "the refund plan"}, repository.Doc{ID: "c", Text: "the"})
	got := ix.Search("the refund", 2)
	if len(got) != 2 || got[0].ID != "b" {
		t.Fatal(got)
	}
	if ix.Search("zzz", 2) != nil || ix.Search("the", -1) != nil {
		t.Fatal("expected nothing")
	}
}

func TestLoopIsBounded(t *testing.T) {
	f := kit.NewFake().Default(kit.CallTools(kit.NewCall("search_docs", map[string]any{"query": "x"})))
	a := Assistant{Model: f, Docs: repository.NewIndex(), Memory: repository.NewFileMemory(filepath.Join(t.TempDir(), "m")), User: "u"}
	if _, err := a.Ask(context.Background(), "q"); err == nil || len(f.Calls()) != maxSteps {
		t.Fatal(err, len(f.Calls()))
	}
}
