package demo

import (
	"context"
	"flag"
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/contamination-check/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// The demo runs on the scripted fake and reaches the verdicts it narrates.
func TestRun(t *testing.T) {
	opts := kit.AddFlags(flag.NewFlagSet("t", flag.ContinueOnError))
	var out strings.Builder
	if err := Run(context.Background(), &out, opts, repository.NewMemory()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`benchmark score 7/10`, `new numbers: 1/10`, `present: true`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}
