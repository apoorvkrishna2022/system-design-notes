// Command debate demonstrates the debate multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/debate/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
