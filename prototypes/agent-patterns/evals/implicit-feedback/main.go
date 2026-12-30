// Command implicit-feedback reads product logs as a quality signal.
package main

import (
	"os"

	"prototypes/agent-patterns/evals/implicit-feedback/internal/demo"
	"prototypes/agent-patterns/evals/implicit-feedback/internal/repository"
)

func main() { demo.Run(os.Stdout, repository.NewMemory()) }
