// Command role-play-crew demonstrates the role-play-crew multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/demo"
)

func main() { cli.Main(demo.Run) }
