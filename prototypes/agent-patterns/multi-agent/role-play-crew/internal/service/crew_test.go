package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/domain"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/repository"
)

func TestInventedFigureIsRejected(t *testing.T) {
	f := kit.NewFake().On("r", kit.Say("40 docks")).On("w").Default(kit.Say("900 docks!"))
	c := Crew{Model: f, Roles: map[string]domain.Role{"r": {Name: "r"}, "w": {Name: "w"}},
		Checks: map[string]Check{"copy": NoNewNumbers}, Outputs: repository.NewMemory()}
	_, err := c.Kickoff(context.Background(), []domain.Task{{ID: "notes", Role: "r"}, {ID: "copy", Role: "w", Needs: []string{"notes"}}})
	if !errors.Is(err, ErrOffRole) || len(f.Calls()) != 4 {
		t.Fatal(err, len(f.Calls()))
	}
}
