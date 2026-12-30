// Command handoffs demonstrates the handoffs multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/handoffs/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
