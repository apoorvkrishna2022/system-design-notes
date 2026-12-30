// Command mixture-of-agents demonstrates the mixture-of-agents multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/mixture-of-agents/internal/demo"
)

func main() { cli.Main(demo.Run) }
