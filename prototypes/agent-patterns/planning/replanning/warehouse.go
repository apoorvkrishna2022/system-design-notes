package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// StockRepository stands for an inventory service. The planner does not know
// the levels until a reservation fails, which is what makes plans go stale.
type StockRepository interface {
	Reserve(warehouse string, qty int) error
	Reserved() int
}

type memoryStock struct {
	mu       sync.Mutex
	stock    map[string]int
	reserved int
}

func newStock(levels map[string]int) *memoryStock { return &memoryStock{stock: levels} }

func (m *memoryStock) Reserve(w string, qty int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	have, ok := m.stock[w]
	if !ok {
		return fmt.Errorf("no warehouse %q", w)
	}
	if qty > have {
		return fmt.Errorf("%s has only %d units, wanted %d", w, have, qty)
	}
	m.stock[w] -= qty
	m.reserved += qty
	return nil
}

func (m *memoryStock) Reserved() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reserved
}

func reserveTool(repo StockRepository) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "reserve", Description: "Reserve units in one warehouse.",
			Schema: kit.Object(map[string]kit.Schema{"warehouse": kit.String("name"), "qty": kit.Integer("units")}, "warehouse", "qty")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct {
				Warehouse string
				Qty       int
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if in.Qty < 1 || in.Qty > 1000 {
				return "", fmt.Errorf("qty %d out of range 1..1000", in.Qty)
			}
			if err := repo.Reserve(in.Warehouse, in.Qty); err != nil {
				return "", err
			}
			return fmt.Sprintf("reserved %d in %s", in.Qty, in.Warehouse), nil
		},
	}
}
