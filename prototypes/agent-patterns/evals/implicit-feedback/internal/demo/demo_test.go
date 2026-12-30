package demo

import (
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/implicit-feedback/internal/repository"
)

// The demo runs on the scripted fake and reaches the verdicts it narrates.
func TestRun(t *testing.T) {
	var out strings.Builder
	Run(&out, repository.NewMemory())
	for _, want := range []string{`success (strict)`, `B: asked again within 3 minutes`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}
