package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/react/internal/repository"
)

// Tools builds the allow-list. Both tools are read-only and check their ranges.
func Tools(towns repository.Towns) *kit.Registry {
	lookup := kit.Tool{
		ToolDef: kit.ToolDef{Name: "population", Description: "Population of a town.",
			Schema: kit.Object(map[string]kit.Schema{"town": kit.String("town name")}, "town")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Town string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			n, err := towns.Population(in.Town)
			if err != nil {
				return "", fmt.Errorf("no town %q; known towns: %s", in.Town, strings.Join(towns.Names(), ", "))
			}
			return fmt.Sprintf("%d", n), nil
		},
	}
	divide := kit.Tool{
		ToolDef: kit.ToolDef{Name: "divide", Description: "a divided by b.",
			Schema: kit.Object(map[string]kit.Schema{"a": kit.Number("dividend"), "b": kit.Number("divisor")}, "a", "b")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ A, B float64 }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			if in.B == 0 {
				return "", errors.New("division by zero")
			}
			return fmt.Sprintf("%g", in.A/in.B), nil
		},
	}
	return kit.NewRegistry(lookup, divide)
}
