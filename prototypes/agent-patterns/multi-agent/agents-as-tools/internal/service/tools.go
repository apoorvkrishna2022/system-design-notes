// Package service wraps whole agents as tools. The manager keeps control of the
// conversation; a specialist is just a function that happens to think.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/agents-as-tools/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

var oneString = func(name, desc string) kit.Schema {
	return kit.Object(map[string]kit.Schema{name: kit.String(desc)}, name)
}

// AsTool turns an agent into a tool. It starts with an EMPTY history: it knows
// only what the manager writes into "request".
func AsTool(m kit.Model, a agent.Agent, description string) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "ask_" + a.Name, Description: description,
			Schema: oneString("request", "complete, self-contained question; the specialist cannot see this conversation")},
		Run: func(ctx context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Request string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			if in.Request == "" || len(in.Request) > 2000 {
				return "", errors.New("request must be 1 to 2000 bytes")
			}
			return agent.Run(ctx, m, a, in.Request)
		},
	}
}

// Specialists builds the two sub-agents. Neither gets an ask_ tool, so agents
// cannot call each other in a circle.
func Specialists(orders repository.Orders, policies repository.Policies, m kit.Model) []kit.Tool {
	order := kit.Tool{
		ToolDef: kit.ToolDef{Name: "get_order", Description: "Fetch an order.", Schema: oneString("id", "order id")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ ID string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			o, err := orders.Order(in.ID)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("order %s: %s, delivered %d days ago", o.ID, o.Item, o.DaysAgo), nil
		},
	}
	policy := kit.Tool{
		ToolDef: kit.ToolDef{Name: "get_policy", Description: "Return window for an item.", Schema: oneString("item", "item name")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Item string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			p, err := policies.Policy(in.Item)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s can be returned within %d days", p.Item, p.WindowDays), nil
		},
	}
	return []kit.Tool{
		AsTool(m, agent.Agent{Name: "orders", System: "You answer questions about orders using get_order.", Tools: kit.NewRegistry(order)}, "Order specialist."),
		AsTool(m, agent.Agent{Name: "policy", System: "You answer questions about return rules using get_policy.", Tools: kit.NewRegistry(policy)}, "Return policy specialist."),
	}
}
