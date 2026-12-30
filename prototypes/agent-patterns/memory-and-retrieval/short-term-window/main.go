// Command short-term-window keeps only the recent part of a conversation.
package main

import (
	"context"
	"io"
	"regexp"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

var order = regexp.MustCompile(`order number is ([A-Z]-\d+)`)

// The scripted chat model can only "remember" what is in the request.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"chat": func(req kit.Request) (*kit.Response, error) {
			for _, m := range req.Messages {
				if f := order.FindStringSubmatch(m.Text); f != nil {
					return kit.Say("Your order number is " + f[1] + ".")(req)
				}
			}
			return kit.Say("I do not know your order number.")(req)
		},
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
