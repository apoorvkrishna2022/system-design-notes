package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/critic/internal/repository"
	"prototypes/agent-patterns/reflection/internal/expr"
)

// Tools are read-only: a lookup and a calculator with no code execution.
func Tools(facts repository.Facts) *kit.Registry {
	return kit.NewRegistry(
		kit.Tool{
			ToolDef: kit.ToolDef{Name: "lookup", Description: "Read one fact. Keys: " + strings.Join(facts.Keys(), ", "),
				Schema: kit.Object(map[string]kit.Schema{"key": kit.String("fact key")}, "key")},
			Run: func(_ context.Context, args json.RawMessage) (string, error) {
				var in struct{ Key string }
				if err := json.Unmarshal(args, &in); err != nil {
					return "", err
				}
				v, ok := facts.Lookup(in.Key)
				if !ok {
					return "", fmt.Errorf("no fact named %q", in.Key)
				}
				return strconv.FormatInt(v, 10), nil
			},
		},
		kit.Tool{
			ToolDef: kit.ToolDef{Name: "calc", Description: "Integer arithmetic: + - * / % ( )",
				Schema: kit.Object(map[string]kit.Schema{"expression": kit.String("e.g. 2*(3+4)")}, "expression")},
			Run: func(_ context.Context, args json.RawMessage) (string, error) {
				var in struct{ Expression string }
				if err := json.Unmarshal(args, &in); err != nil {
					return "", err
				}
				v, err := expr.Eval(in.Expression, nil)
				return strconv.FormatInt(v, 10), err
			},
		},
	)
}
