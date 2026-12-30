// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/handoffs/internal/repository"
	"prototypes/agent-patterns/multi-agent/handoffs/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

var invoices = map[string]string{"INV-7": "amount 499, status charged twice"}

func invoiceTool() kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "lookup_invoice", Description: "Look up an invoice.",
			Schema: kit.Object(map[string]kit.Schema{"id": kit.String("invoice id")}, "id")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ ID string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			v, ok := invoices[in.ID]
			if !ok {
				return "", errors.New("no such invoice")
			}
			return in.ID + ": " + v, nil
		},
	}
}

func transfer(to string) kit.Step { return kit.CallTools(kit.NewCall("transfer_to_"+to, "{}")) }

func script() *kit.Fake {
	return kit.NewFake().
		On("triage", transfer("billing"), transfer("billing")).
		On("billing",
			kit.CallTools(kit.NewCall("lookup_invoice", map[string]any{"id": "INV-7"})),
			agent.Quote("I checked: "),
			kit.Say("You are welcome."),
			// second conversation: the failure case
			transfer("tech"), transfer("tech")).
		On("tech", transfer("billing"), transfer("billing"))
}

// Run executes two conversations.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
	sessions := repository.NewMemory()
	swarm := service.Swarm{
		Model: kit.Traced(kit.Limit(live, budget), trace), Entry: "triage", Sessions: sessions,
		Peers: map[string]service.Peer{
			"triage":  {System: "Route the user. Do not solve problems yourself.", Handoffs: []string{"billing", "tech"}},
			"billing": {System: "You handle money. Transfer app faults to tech.", Tools: []kit.Tool{invoiceTool()}, Handoffs: []string{"tech"}},
			"tech":    {System: "You handle app faults. Transfer money issues to billing.", Handoffs: []string{"billing"}},
		},
	}
	talk := func(id string, lines ...string) error {
		for _, line := range lines {
			reply, err := swarm.Handle(ctx, id, line)
			if err != nil {
				return err
			}
			trace.Log("", "reply", "%s", reply)
		}
		s, _ := sessions.Load(id)
		fmt.Fprintf(w, "ownership path: %s\n", strings.Join(s.Path, " -> "))
		return nil
	}
	trace.Section("normal: triage hands off, billing keeps the next turn")
	if err := talk("alice", "I was charged twice, invoice INV-7.", "Thanks!"); err != nil {
		return err
	}
	trace.Section("failure: billing and tech each think it is the other's job")
	if err := talk("bob", "The app charged me when it crashed."); err != nil {
		return err
	}
	fmt.Fprintf(w, "spend: %s\n", budget)
	return nil
}
