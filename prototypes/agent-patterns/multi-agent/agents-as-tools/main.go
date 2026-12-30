// Command agents-as-tools demonstrates the agents-as-tools multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/agents-as-tools/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
