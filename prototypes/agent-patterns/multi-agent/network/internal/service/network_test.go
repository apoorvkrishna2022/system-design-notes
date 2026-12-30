package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/network/internal/repository"
)

func net(f *kit.Fake) Network {
	return Network{Model: f, Peers: map[string]string{"a": "", "b": ""}, Mail: repository.NewMailbox(), Memory: repository.NewMemory()}
}

func send(to, text string) kit.Step {
	return kit.CallTools(kit.NewCall("send", map[string]any{"to": to, "text": text}))
}

func TestPolitenessLoopIsCut(t *testing.T) {
	f := kit.NewFake().
		On("a", send("b", "Thanks!"), kit.Say(""), send("b", "thanks! "), kit.Say("")).
		On("b", send("a", "Welcome!"), kit.Say(""))
	if _, err := net(f).Run(context.Background(), "a", "t"); !errors.Is(err, ErrQuiet) {
		t.Fatal(err)
	}
}

func TestDeliveryLimit(t *testing.T) {
	f := kit.NewFake().On("a", send("b", "1"), kit.Say("")).On("b", send("a", "2"), kit.Say(""))
	n := net(f)
	n.MaxDeliveries = 2
	if _, err := n.Run(context.Background(), "a", "t"); !errors.Is(err, ErrTooManyMessages) {
		t.Fatal(err)
	}
}
