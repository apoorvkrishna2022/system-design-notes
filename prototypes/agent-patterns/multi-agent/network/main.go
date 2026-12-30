// Command network demonstrates the network multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/network/internal/demo"
)

func main() { cli.Main(demo.Run) }
