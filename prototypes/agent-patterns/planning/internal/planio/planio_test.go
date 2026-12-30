package planio

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestDecodeRejectsBadReplies(t *testing.T) {
	s := kit.Object(map[string]kit.Schema{"a": kit.String("")}, "a")
	var v struct{ A string }
	for _, bad := range []string{"sure! here it is", `{"a":1}`, `{"a":"x","b":2}`, `{"a":"x"} trailing`} {
		if Decode(bad, s, &v) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if err := Decode("```json\n{\"a\":\"x\"}\n```", s, &v); err != nil || v.A != "x" {
		t.Fatal(err, v)
	}
}

func TestSum(t *testing.T) {
	reg := kit.NewRegistry(Sum())
	if r := reg.Execute(context.Background(), kit.NewCall("sum", `{"numbers":["2","40"]}`)); r.Content != "42" {
		t.Fatal(r)
	}
	for _, bad := range []string{`{"numbers":["2 3"]}`, `{"numbers":["x"]}`, `{"numbers":[]}`} {
		if r := reg.Execute(context.Background(), kit.NewCall("sum", bad)); !r.IsError {
			t.Errorf("accepted %s: %s", bad, r.Content)
		}
	}
}
