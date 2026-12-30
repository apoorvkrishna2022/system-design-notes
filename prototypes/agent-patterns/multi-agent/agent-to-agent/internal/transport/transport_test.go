package transport

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/repository"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

func start(t *testing.T, f *kit.Fake, cardURL string) string {
	t.Helper()
	card := domain.Card{}
	srv := httptest.NewUnstartedServer(nil)
	base := "http://" + srv.Listener.Addr().String()
	if cardURL == "" {
		cardURL = base + "/rpc"
	}
	card.SupportedInterfaces = []domain.Interface{{URL: cardURL, ProtocolBinding: "JSONRPC", ProtocolVersion: "1.0"}}
	srv.Config.Handler = Handler(service.Remote{Model: f, Agent: agent.Agent{Name: "r"}, Tasks: repository.NewMemory()}, card)
	srv.Start()
	t.Cleanup(srv.Close)
	return base
}

func code(err error) int {
	var e *RPCError
	if errors.As(err, &e) {
		return e.Code
	}
	return 0
}

func TestLifecycleAndErrors(t *testing.T) {
	ctx := context.Background()
	c, err := Discover(ctx, start(t, kit.NewFake(kit.Say("NEED: city?"), kit.Say("42")), ""))
	if err != nil {
		t.Fatal(err)
	}
	task, err := c.Send(ctx, "m1", "", "quote")
	if err != nil || task.Status.State != domain.InputRequired {
		t.Fatal(task, err)
	}
	task, err = c.Send(ctx, "m2", task.ID, "Pune")
	if err != nil || task.Status.State != domain.Completed || task.Artifacts[0].Parts[0].Text != "42" {
		t.Fatal(task, err)
	}
	if _, err := c.Send(ctx, "m3", task.ID, "again"); code(err) != -32004 {
		t.Fatal(err)
	}
	if _, err := c.Cancel(ctx, task.ID); code(err) != -32002 {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "nope"); code(err) != -32001 {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "DeleteEverything", nil, nil); code(err) != -32601 {
		t.Fatal(err)
	}
}

func TestCardPointingElsewhereIsRefused(t *testing.T) {
	if _, err := Discover(context.Background(), start(t, kit.NewFake(), "http://elsewhere.invalid/rpc")); err == nil {
		t.Fatal("accepted a foreign endpoint")
	}
}
