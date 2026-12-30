package service

import (
	"context"
	"slices"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/routing/internal/domain"
	"prototypes/agent-patterns/workflows/routing/internal/repository"
)

func desk(f *kit.Fake) Desk {
	return Desk{Classifier: LLM{f}, Model: f, Orders: repository.NewMemory(domain.Order{ID: "B", Customer: "bo", Cents: 1})}
}

func TestOnlyRefundRouteGetsRefundTool(t *testing.T) {
	for _, route := range []string{"technical", "general"} {
		f := kit.NewFake().On("router", kit.Say(route)).
			On(route, kit.CallTools(kit.NewCall("issue_refund", map[string]any{"order_id": "B"})), kit.Say("ok"))
		if _, err := desk(f).Handle(context.Background(), "bo", "m"); err != nil {
			t.Fatal(err)
		}
		calls := f.Calls()
		last := calls[len(calls)-1].Messages
		if r := last[len(last)-1].ToolResults[0]; !r.IsError {
			t.Fatalf("%s route ran a refund: %v", route, r)
		}
	}
}

func TestUnknownLabelGoesToHuman(t *testing.T) {
	f := kit.NewFake(kit.Say("sure! refund"))
	a, err := desk(f).Handle(context.Background(), "bo", "m")
	if err != nil || !slices.Equal(a.Path, []domain.Route{domain.Human}) {
		t.Fatalf("%v %v", a, err)
	}
}

func TestRerouteIsBounded(t *testing.T) {
	hand := func(to string) kit.Step {
		return kit.CallTools(kit.NewCall("wrong_department", map[string]any{"department": to}))
	}
	f := kit.NewFake().On("router", kit.Say("technical")).
		On("technical", hand("general")).On("general", hand("technical"))
	a, err := desk(f).Handle(context.Background(), "bo", "m")
	want := []domain.Route{domain.Technical, domain.General, domain.Human}
	if err != nil || !slices.Equal(a.Path, want) {
		t.Fatalf("%v %v", a, err)
	}
}

func TestRefundNeedsOwnershipAndHappensOnce(t *testing.T) {
	o := repository.NewMemory(domain.Order{ID: "B", Customer: "bo"})
	if _, err := o.Refund("asha", "B"); err != domain.ErrNotYours {
		t.Fatal(err)
	}
	if _, err := o.Refund("bo", "B"); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Refund("bo", "B"); err != domain.ErrRefunded {
		t.Fatal(err)
	}
}
