// Command sequential-pipeline demonstrates the sequential-pipeline multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/demo"
)

func main() { cli.Main(demo.Run) }
