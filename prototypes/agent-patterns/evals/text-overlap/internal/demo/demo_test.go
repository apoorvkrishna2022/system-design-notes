package demo

import (
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/text-overlap/internal/repository"
)

func TestRunCompletes(t *testing.T) {
	var b strings.Builder
	Run(&b, repository.NewMemory())
	if !strings.Contains(b.String(), "FOOLED") {
		t.Fatal("demo must show the naive metric being fooled")
	}
}
