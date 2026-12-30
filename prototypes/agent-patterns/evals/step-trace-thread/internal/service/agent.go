// Package service runs a small support agent and scores it at three levels.
package service

import (
	"context"
	"encoding/json"
	"fmt"

	"prototypes/agent-patterns/evals/step-trace-thread/internal/domain"
	"prototypes/agent-patterns/evals/step-trace-thread/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// MaxStepsPerTurn bounds one turn.
const MaxStepsPerTurn = 5

const system = "You are a support agent for orders. Use the tools. Amounts are in cents."

// Tools exposes the order database to the agent.
func Tools(orders repository.Orders) *kit.Registry {
	id := kit.String("order id")
	type args struct {
		OrderID string `json:"order_id"`
		Cents   int    `json:"cents"`
	}
	tool := func(name, desc string, schema kit.Schema, run func(args) (string, error)) kit.Tool {
		return kit.Tool{
			ToolDef: kit.ToolDef{Name: name, Description: desc, Schema: schema},
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var a args
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				return run(a)
			},
		}
	}
	return kit.NewRegistry(
		tool("lookup_order", "Show an order.", kit.Object(map[string]kit.Schema{"order_id": id}, "order_id"),
			func(a args) (string, error) {
				o, err := orders.Get(a.OrderID)
				return fmt.Sprintf("order %s total %d refunded %d", o.ID, o.Total, o.Refunded()), err
			}),
		tool("refund", "Refund part or all of an order.",
			kit.Object(map[string]kit.Schema{"order_id": id, "cents": kit.Integer("amount")}, "order_id", "cents"),
			func(a args) (string, error) {
				if err := orders.AddRefund(a.OrderID, a.Cents); err != nil {
					return "", err
				}
				return fmt.Sprintf("refunded %d on %s", a.Cents, a.OrderID), nil
			}),
	)
}

// Agent answers one conversation and records a trace per turn.
type Agent struct {
	Model   kit.Model
	Tools   *kit.Registry
	Threads repository.Threads
}

// Converse plays the customer's messages in order.
func (a Agent) Converse(ctx context.Context, threadID string, userTurns []string) error {
	var history []kit.Message
	for _, user := range userTurns {
		trace := domain.Trace{User: user}
		history = append(history, kit.User(user))
		budget := kit.NewBudget(kit.Limits{MaxCalls: MaxStepsPerTurn})
		model := kit.Limit(a.Model, budget)
		for {
			resp, err := model.Complete(ctx, kit.Request{Agent: threadID, System: system, Messages: history, Tools: a.Tools.Defs()})
			if err == nil {
				err = resp.Err()
			}
			if err != nil {
				a.Threads.Append(threadID, trace) // keep the evidence
				return err
			}
			history = append(history, resp.Message)
			if resp.StopReason != kit.StopToolUse {
				trace.Steps = append(trace.Steps, domain.Step{Output: resp.Message.Text})
				break
			}
			results := a.Tools.ExecuteAll(ctx, resp.Message.ToolCalls)
			for i, c := range resp.Message.ToolCalls {
				trace.Steps = append(trace.Steps, domain.Step{Tool: c.Name, Args: string(c.Args), Output: results[i].Content, Failed: results[i].IsError})
			}
			history = append(history, kit.Results(results...))
		}
		a.Threads.Append(threadID, trace)
	}
	return nil
}
