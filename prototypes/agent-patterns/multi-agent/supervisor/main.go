// Command supervisor demonstrates the supervisor multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/demo"
)

func main() { cli.Main(demo.Run) }
