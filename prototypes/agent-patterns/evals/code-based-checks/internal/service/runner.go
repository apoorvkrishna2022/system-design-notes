package service

import (
	"context"
	"encoding/json"
	"fmt"

	"prototypes/agent-patterns/evals/code-based-checks/internal/domain"
	"prototypes/agent-patterns/evals/code-based-checks/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Outcome is one graded order.
type Outcome struct {
	OrderID string
	Report  domain.Report
}

// Runner asks the model for an invoice per order and grades it.
type Runner struct {
	orders repository.Orders
	model  kit.Model
}

// NewRunner injects the ground truth and the model under test.
func NewRunner(o repository.Orders, m kit.Model) *Runner { return &Runner{o, m} }

// Run makes one call per order.
func (r *Runner) Run(ctx context.Context) ([]Outcome, error) {
	var out []Outcome
	for _, id := range r.orders.IDs() {
		o, err := r.orders.Get(id)
		if err != nil {
			return out, err
		}
		qty, _ := json.Marshal(o.Qty)
		price, _ := json.Marshal(o.Prices)
		prompt := fmt.Sprintf(`Make an invoice. Ordered: %s. Unit prices in cents: %s. Reply with JSON only: {"lines":[{"sku","qty","unit_cents"}],"total_cents"}`, qty, price)
		reply, err := kit.Ask(ctx, r.model, id, "You write invoices.", prompt)
		if err != nil {
			return out, fmt.Errorf("order %s: %w", id, err)
		}
		out = append(out, Outcome{OrderID: id, Report: Grade(o, reply)})
	}
	return out, nil
}
