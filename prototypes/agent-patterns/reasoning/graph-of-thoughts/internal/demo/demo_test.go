package demo

import (
	"context"
	"testing"

	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/repository"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/service"
)

func TestScriptRecoversFromAllMistakes(t *testing.T) {
	got, err := service.New(Script(), repository.NewMemory(), nil).Sort(context.Background(), Input)
	if err != nil || got.Errors != 0 || len(got.Items) != len(Input) {
		t.Fatal(got, err)
	}
}
