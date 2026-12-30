package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Order is what the rest of the program wants instead of free text.
type Order struct {
	Customer string `json:"customer"`
	Items    []Item `json:"items"`
	Total    int    `json:"total"`
}

// Item is one order line.
type Item struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"`
}

var orderSchema = kit.Object(map[string]kit.Schema{
	"customer": kit.String("customer name"),
	"items": kit.Array("order lines", kit.Object(map[string]kit.Schema{
		"sku":        kit.Enum("product code", "KET-1", "TOA-2"),
		"quantity":   kit.Integer("units"),
		"unit_price": kit.Integer("rupees per unit"),
	}, "sku", "quantity", "unit_price")),
	"total": kit.Integer("rupees, sum of quantity*unit_price"),
}, "customer", "items", "total")

// ErrUnrepairable means every attempt failed; send the input to a person.
var ErrUnrepairable = errors.New("no valid output after all attempts")

// stripFence removes a ``` wrapper, the most common "almost JSON" reply. Cheap
// deterministic fixes come before paying for another model call.
func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") || !strings.HasSuffix(s, "```") || len(s) < 6 {
		return s
	}
	s = strings.TrimSuffix(s, "```")
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	return s
}

// parseOrder validates in two layers: the schema (shape and types) and then the
// business rules a schema cannot express.
func parseOrder(reply string) (Order, error) {
	raw := []byte(stripFence(reply))
	if err := orderSchema.Validate(raw); err != nil {
		return Order{}, fmt.Errorf("schema: %w", err)
	}
	var o Order
	if err := json.Unmarshal(raw, &o); err != nil {
		return Order{}, fmt.Errorf("decode: %w", err)
	}
	if len(o.Items) == 0 {
		return Order{}, errors.New("rule: an order needs at least one item")
	}
	sum := 0
	for i, it := range o.Items {
		if it.Quantity < 1 || it.Quantity > 100 || it.UnitPrice < 1 || it.UnitPrice > 1_000_000 {
			return Order{}, fmt.Errorf("rule: items[%d] quantity or unit_price out of range", i)
		}
		sum += it.Quantity * it.UnitPrice
	}
	if sum != o.Total {
		return Order{}, fmt.Errorf("rule: total is %d but the items add up to %d", o.Total, sum)
	}
	return o, nil
}

// extract asks, validates, and on failure shows the model its own reply plus
// the exact error. It returns the number of attempts used.
func extract(ctx context.Context, model kit.Model, email string, maxAttempts int) (Order, int, error) {
	schema, err := json.Marshal(orderSchema)
	if err != nil {
		return Order{}, 0, err
	}
	history := []kit.Message{kit.User("Extract the order from this email:\n" + email)}
	var last error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		resp, err := model.Complete(ctx, kit.Request{
			System:   "Reply with JSON only, matching this schema: " + string(schema),
			Messages: history,
		})
		if err != nil {
			return Order{}, attempt, err
		}
		if err := resp.Err(); err != nil {
			return Order{}, attempt, err // truncated JSON must not be "repaired" by guessing
		}
		o, err := parseOrder(resp.Message.Text)
		if err == nil {
			return o, attempt, nil
		}
		last = err
		history = append(history, resp.Message,
			kit.User("That was rejected: "+err.Error()+". Reply with the corrected JSON only."))
	}
	return Order{}, maxAttempts, fmt.Errorf("%w: last error: %v", ErrUnrepairable, last)
}
