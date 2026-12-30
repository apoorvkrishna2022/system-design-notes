// Command agent-to-agent demonstrates the agent-to-agent multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
