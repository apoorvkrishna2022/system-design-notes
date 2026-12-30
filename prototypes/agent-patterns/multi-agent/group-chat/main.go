// Command group-chat demonstrates the group-chat multi-agent pattern.
package main

import (
	"prototypes/agent-patterns/multi-agent/group-chat/internal/demo"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func main() { cli.Main(demo.Run) }
