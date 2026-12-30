package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/blackboard/internal/domain"
	"prototypes/agent-patterns/multi-agent/blackboard/internal/repository"
)

func TestOrderComesFromDataAndStallIsDetected(t *testing.T) {
	board := repository.NewMemory()
	board.Post(domain.Entry{Key: "in", Value: "x"})
	f := kit.NewFake().On("first", kit.Say(`{"key":"mid","value":"m"}`)).On("second").
		Default(kit.Say(`{"key":"in","value":"overwrite"}`))
	c := Controller{Model: f, Board: board, Sources: []domain.Source{
		{Name: "second", Reads: []string{"mid"}, Writes: "out"},
		{Name: "first", Reads: []string{"in"}, Writes: "mid"},
	}}
	if _, err := c.Solve(context.Background(), "out"); !errors.Is(err, ErrStalled) {
		t.Fatal(err)
	}
	if e, _ := board.Get("in"); e.Value != "x" || len(f.Calls()) != 3 || f.Calls()[0].Agent != "first" {
		t.Fatal(e, len(f.Calls()))
	}
}

func TestSourceCannotWriteAnotherKey(t *testing.T) {
	board := repository.NewMemory()
	f := kit.NewFake().Default(kit.Say(`{"key":"goal","value":"taken"}`))
	c := Controller{Model: f, Board: board, Sources: []domain.Source{{Name: "intruder", Writes: "mine"}}}
	if _, err := c.Solve(context.Background(), "goal"); !errors.Is(err, ErrStalled) {
		t.Fatal(err)
	}
	if len(board.Entries()) != 0 {
		t.Fatal(board.Entries())
	}
}
