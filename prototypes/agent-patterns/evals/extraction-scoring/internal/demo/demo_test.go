package demo

import (
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/extraction-scoring/internal/repository"
)

func TestRunCompletes(t *testing.T) {
	var b strings.Builder
	Run(&b, repository.NewMemory())
	if !strings.Contains(b.String(), "FOOLED") {
		t.Fatal("demo must show the naive metric being fooled")
	}
}
