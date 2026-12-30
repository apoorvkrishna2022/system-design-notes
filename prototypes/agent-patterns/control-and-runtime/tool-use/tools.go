package main

import (
	"context"
	"encoding/json"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
)

type product struct {
	Price int // in rupees
	Stock int
}

var catalog = map[string]product{
	"kettle":  {Price: 1499, Stock: 4},
	"toaster": {Price: 2199, Stock: 0},
}

// shopTools is the allow-list. The schema checks the shape of the arguments;
// each Run checks their meaning.
func shopTools() *kit.Registry {
	lookup := kit.Tool{
		ToolDef: kit.ToolDef{
			Name:        "lookup_product",
			Description: "Price (rupees) and stock of one product, by name.",
			Schema:      kit.Object(map[string]kit.Schema{"name": kit.String("product name, lower case")}, "name"),
		},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ Name string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			p, ok := catalog[in.Name]
			if !ok {
				return "", fmt.Errorf("no product %q", in.Name)
			}
			return fmt.Sprintf(`{"name":%q,"price":%d,"stock":%d}`, in.Name, p.Price, p.Stock), nil
		},
	}
	total := kit.Tool{
		ToolDef: kit.ToolDef{
			Name:        "order_total",
			Description: "Total price in rupees for a quantity of one product.",
			Schema: kit.Object(map[string]kit.Schema{
				"name":     kit.String("product name"),
				"quantity": kit.Integer("1 to 10"),
			}, "name", "quantity"),
		},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct {
				Name     string
				Quantity int
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			p, ok := catalog[in.Name]
			switch {
			case !ok:
				return "", fmt.Errorf("no product %q", in.Name)
			case in.Quantity < 1 || in.Quantity > 10:
				return "", fmt.Errorf("quantity must be 1..10, got %d", in.Quantity)
			case in.Quantity > p.Stock:
				return "", fmt.Errorf("only %d %s in stock", p.Stock, in.Name)
			}
			return fmt.Sprintf("%d x %s = %d rupees", in.Quantity, in.Name, in.Quantity*p.Price), nil
		},
	}
	return kit.NewRegistry(lookup, total)
}
