package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/group-chat/internal/repository"
)

func TestManagerCannotLetOneMemberMonopolise(t *testing.T) {
	f := kit.NewFake().On("manager").Default(kit.Say(`{"speaker":"writer"}`))
	tr := repository.NewMemory()
	c := Chat{Model: f, Members: []Member{{Name: "writer"}, {Name: "critic"}}, Approver: "critic", Transcript: tr, MaxTurns: 4}
	f.On("writer", kit.Say("APPROVED, says me"), kit.Say("APPROVED, me again")).On("critic", kit.Say("no"), kit.Say("no"))
	f.On("manager", kit.Say(`{"speaker":"writer"}`), kit.Say(`{"speaker":"writer"}`), kit.Say(`{"speaker":"writer"}`), kit.Say(`{"speaker":"nobody"}`))
	if _, err := c.Run(context.Background(), "t"); !errors.Is(err, ErrNoConsensus) {
		t.Fatal("only the approver may end the chat:", err)
	}
	got := tr.Turns()
	for i := 2; i < len(got); i++ {
		if got[i].Speaker == got[i-1].Speaker {
			t.Fatal("same speaker twice", got)
		}
	}
}
