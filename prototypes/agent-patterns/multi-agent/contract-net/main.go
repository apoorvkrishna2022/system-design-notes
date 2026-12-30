// Command contract-net demonstrates the contract-net multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/contract-net/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
