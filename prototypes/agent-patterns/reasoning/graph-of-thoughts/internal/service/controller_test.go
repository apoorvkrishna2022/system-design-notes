package service

import (
	"context"
	"slices"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/repository"
)

func TestScore(t *testing.T) {
	if s := domain.Score([]int{2, 1, 3}, []int{1, 2, 3}); s != 0 {
		t.Fatal(s)
	}
	if s := domain.Score([]int{1, 2}, []int{2, 2}); s != 2 {
		t.Fatal(s)
	}
}

func TestMergeHasTwoParentsAndRefineIsBounded(t *testing.T) {
	fake := kit.NewFake().On("sort", kit.Say("1 2"), kit.Say("3 4")).
		On("merge", kit.Say("junk")).On("refine", kit.Say(""), kit.Say(""), kit.Say("1 2 3 4"))
	g := repository.NewMemory()
	c := New(fake, g, nil)
	c.ChunkSize = 2
	got, err := c.Sort(context.Background(), []int{2, 1, 4, 3})
	if err != nil || got.Errors == 0 || got.Op != "merge" || len(got.Parents) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if len(fake.Calls()) != 5 {
		t.Fatal(len(fake.Calls()))
	}
}

func TestGraphRejectsUnknownParent(t *testing.T) {
	if _, err := repository.NewMemory().Add(domain.Thought{Parents: []int{1}}); err == nil {
		t.Fatal("cycle or dangling edge accepted")
	}
}

func TestSorted(t *testing.T) {
	fake := kit.NewFake(kit.Say("1, 2"))
	got, err := New(fake, repository.NewMemory(), nil).Sort(context.Background(), []int{2, 1})
	if err != nil || !slices.Equal(got.Items, []int{1, 2}) {
		t.Fatal(got, err)
	}
}
