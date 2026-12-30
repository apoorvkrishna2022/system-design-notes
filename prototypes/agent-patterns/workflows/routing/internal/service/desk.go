package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/routing/internal/domain"
	"prototypes/agent-patterns/workflows/routing/internal/repository"
)

const (
	handoffTool = "wrong_department"
	maxSteps    = 4 // model calls inside one handler
	maxReroutes = 1
)

// Desk routes a message and runs the chosen handler.
type Desk struct {
	Classifier Classifier
	Model      kit.Model
	Orders     repository.Orders
	Trace      *kit.Trace
}

// Answer is what the customer gets, plus the path taken.
type Answer struct {
	Path []domain.Route
	Text string
}

// Handle routes message. customer comes from the authenticated session, never
// from the message text or the model.
func (d Desk) Handle(ctx context.Context, customer, message string) (Answer, error) {
	var a Answer
	route, err := d.Classifier.Classify(ctx, message)
	if err != nil {
		if errors.Is(err, kit.ErrBudget) {
			return a, err
		}
		d.Trace.Log("router", "fallback", "%v", err)
		route = domain.Human
	}
	for reroutes := 0; ; reroutes++ {
		a.Path = append(a.Path, route)
		d.Trace.Log("router", "route", "%s", route)
		if route == domain.Human {
			a.Text = "A human agent will reply shortly."
			return a, nil
		}
		text, next, err := d.run(ctx, route, customer, message)
		if err != nil {
			return a, err
		}
		if next == "" {
			a.Text = text
			return a, nil
		}
		// The handler says the router was wrong. Allow one correction only, or
		// two handlers could bounce a message between them forever.
		route = next
		if reroutes >= maxReroutes || route == a.Path[len(a.Path)-1] {
			route = domain.Human
		}
	}
}

// run is one specialised handler: its own prompt and its own tool set.
func (d Desk) run(ctx context.Context, route domain.Route, customer, message string) (string, domain.Route, error) {
	var next domain.Route
	handoff := kit.Tool{
		ToolDef: kit.ToolDef{Name: handoffTool, Description: "Use when this request belongs elsewhere.",
			Schema: kit.Object(map[string]kit.Schema{"department": kit.Enum("where it belongs",
				string(domain.Refund), string(domain.Technical), string(domain.General))}, "department")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Department domain.Route }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			next = in.Department
			return "handed over", nil
		},
	}
	system := map[domain.Route]string{
		domain.Refund:    "You handle refunds. Use issue_refund; report exactly what it returns.",
		domain.Technical: "You are technical support. Give concrete troubleshooting steps. You cannot issue refunds.",
		domain.General:   "You answer general questions briefly. You cannot issue refunds.",
	}[route]
	tools := kit.NewRegistry(handoff)
	if route == domain.Refund { // least privilege: no other route can move money
		if err := tools.Register(d.refundTool(customer)); err != nil {
			return "", "", err
		}
	}
	history := []kit.Message{kit.User(message)}
	for step := 0; step < maxSteps; step++ {
		resp, err := d.Model.Complete(ctx, kit.Request{Agent: string(route), System: system, Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, "", nil
		}
		results := tools.ExecuteAll(ctx, resp.Message.ToolCalls)
		if next != "" {
			return "", next, nil
		}
		history = append(history, kit.Results(results...))
	}
	return "", "", fmt.Errorf("handler %s did not finish in %d steps", route, maxSteps)
}

func (d Desk) refundTool(customer string) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "issue_refund", Description: "Refund one of this customer's orders in full.",
			Schema: kit.Object(map[string]kit.Schema{"order_id": kit.String("e.g. A-100")}, "order_id")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct {
				OrderID string `json:"order_id"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			o, err := d.Orders.Refund(customer, in.OrderID)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("refunded %d.%02d for %s", o.Cents/100, o.Cents%100, o.ID), nil
		},
	}
}
