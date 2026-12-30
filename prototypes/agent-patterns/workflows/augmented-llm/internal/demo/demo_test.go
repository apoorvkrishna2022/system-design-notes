package demo

import (
	"bytes"
	"context"
	"flag"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// The default (offline) demo must run and reach each of its scenarios.
func TestDemo(t *testing.T) {
	var out bytes.Buffer
	if err := Run(context.Background(), &out, kit.AddFlags(flag.NewFlagSet("t", flag.ContinueOnError))); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"According to the help centre: [export]", "refused: you may only remember"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q", want)
		}
	}
}
