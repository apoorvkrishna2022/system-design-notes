// Package service holds the business rules, the tools and the graders.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/task-success-state/internal/domain"
	"prototypes/agent-patterns/evals/task-success-state/internal/repository"
)

// Apply performs one action under the shop's rules. The agent's tools and the
// gold actions both go through here.
func Apply(repo repository.Orders, a domain.Action) error {
	o, err := repo.Get(a.OrderID)
	if err != nil {
		return err
	}
	if o.Status != "pending" {
		return domain.ErrNotPending
	}
	switch a.Kind {
	case "cancel":
		o.Status = "cancelled"
	case "address":
		if a.Value == "" || len(a.Value) > 200 {
			return fmt.Errorf("address must be 1 to 200 bytes")
		}
		o.Address = a.Value
	default:
		return fmt.Errorf("unknown action %q", a.Kind)
	}
	return repo.Put(o)
}

// Tools exposes the shop to the agent under test.
func Tools(repo repository.Orders) *kit.Registry {
	type args struct {
		OrderID string `json:"order_id"`
		Address string `json:"address"`
	}
	id := kit.String("order id")
	tool := func(name string, schema kit.Schema, run func(args) (string, error)) kit.Tool {
		return kit.Tool{ToolDef: kit.ToolDef{Name: name, Description: name, Schema: schema},
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var a args
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				return run(a)
			}}
	}
	return kit.NewRegistry(
		tool("list_orders", kit.Object(nil), func(args) (string, error) {
			var b strings.Builder
			for _, o := range repo.List() {
				fmt.Fprintf(&b, "%s %s %s total=%d to %s; ", o.ID, o.Item, o.Status, o.Total, o.Address)
			}
			return b.String(), nil
		}),
		tool("cancel_order", kit.Object(map[string]kit.Schema{"order_id": id}, "order_id"), func(a args) (string, error) {
			return "cancelled " + a.OrderID, Apply(repo, domain.Action{Kind: "cancel", OrderID: a.OrderID})
		}),
		tool("set_address", kit.Object(map[string]kit.Schema{"order_id": id, "address": kit.String("new address")}, "order_id", "address"), func(a args) (string, error) {
			return "address updated", Apply(repo, domain.Action{Kind: "address", OrderID: a.OrderID, Value: a.Address})
		}),
	)
}

// MaxTurns bounds the agent loop.
const MaxTurns = 6

// Solve runs the agent and returns its final reply.
func Solve(ctx context.Context, m kit.Model, tools *kit.Registry, prompt string) (string, error) {
	history := []kit.Message{kit.User(prompt)}
	for range MaxTurns {
		resp, err := m.Complete(ctx, kit.Request{Agent: "agent", System: "You are a shop assistant. Change only what the user asked for.", Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, nil
		}
		history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	return "", fmt.Errorf("turn limit %d reached", MaxTurns)
}
