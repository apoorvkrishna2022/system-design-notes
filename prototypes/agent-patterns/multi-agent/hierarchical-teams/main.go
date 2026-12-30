// Command hierarchical-teams demonstrates the hierarchical-teams multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
