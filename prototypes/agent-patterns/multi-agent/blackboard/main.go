// Command blackboard demonstrates the blackboard multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/blackboard/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
