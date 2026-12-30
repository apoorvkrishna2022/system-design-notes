// Command text-overlap is an eval-pattern prototype; see README.md.
// It only wires the layers: repository -> demo (which calls the service).
package main

import (
	"os"

	"prototypes/agent-patterns/evals/text-overlap/internal/demo"
	"prototypes/agent-patterns/evals/text-overlap/internal/repository"
)

func main() { demo.Run(os.Stdout, repository.NewMemory()) }
