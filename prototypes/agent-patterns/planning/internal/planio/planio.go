// Package planio is what the planning prototypes share: reading structured
// model output safely, and a few deterministic offline tools. It holds no
// pattern control flow.
package planio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Decode checks a model reply against a schema and only then unmarshals it. The
// reply is untrusted: prose, wrong types and extra fields are all rejected. A
// surrounding code fence is tolerated because models often add one.
func Decode(text string, schema kit.Schema, v any) error {
	s := strings.TrimSpace(text)
	if rest, ok := strings.CutPrefix(s, "```"); ok {
		rest = strings.TrimPrefix(rest, "json")
		s = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
	}
	if err := schema.Validate([]byte(s)); err != nil {
		return err
	}
	return json.Unmarshal([]byte(s), v)
}

// Lookup is a read-only tool over a fixed table: it takes {"key": "..."}. It
// stands in for a database or search API.
func Lookup(name, desc string, table map[string]string) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: name, Description: desc,
			Schema: kit.Object(map[string]kit.Schema{"key": kit.String("what to look up")}, "key")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ Key string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			v, ok := table[in.Key]
			if !ok {
				return "", fmt.Errorf("no record for %q", in.Key)
			}
			return v, nil
		},
	}
}

// Sum is a calculator tool: it adds the integers in {"numbers": ["3","4"]}.
// Numbers arrive as strings so that a plan can fill them from earlier results.
func Sum() kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "sum", Description: "Add whole numbers given as strings.",
			Schema: kit.Object(map[string]kit.Schema{"numbers": kit.Array("addends", kit.String("integer"))}, "numbers")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ Numbers []string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if len(in.Numbers) == 0 || len(in.Numbers) > 100 {
				return "", errors.New("need 1 to 100 numbers")
			}
			var total int64
			for _, s := range in.Numbers {
				var n int64
				var extra string
				if c, _ := fmt.Sscan(s, &n, &extra); c != 1 || n > 1e12 || n < -1e12 {
					return "", fmt.Errorf("%q is not a usable integer", s)
				}
				total += n
			}
			return fmt.Sprint(total), nil
		},
	}
}
