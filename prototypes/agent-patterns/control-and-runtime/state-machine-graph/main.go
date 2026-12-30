// Command state-machine-graph runs an agent as an explicit graph.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	fmt.Fprint(w, "\n", supportGraph(nil).Mermaid())

	for _, s := range []struct {
		title, ticket string
		fake          *kit.Fake
	}{
		{"one revision loop", "I was charged twice.", kit.NewFake().
			On("classifier", kit.Say("billing")).
			On("billing", kit.Say("We see it."), kit.Say("We see the double charge and will reverse it in 5 days.")).
			On("reviewer", kit.Say("Say what happens next."), kit.Say("APPROVE"))},
		{"reviewer never satisfied: bounded, then escalated", "The app crashes.", kit.NewFake().
			On("classifier", kit.Say("technical")).
			On("technical", kit.Say("Reinstall."), kit.Say("Reinstall?"), kit.Say("Please reinstall.")).
			On("reviewer", kit.Say("no"), kit.Say("no"), kit.Say("no"))},
		{"classifier invents a label", "Do you sell hats?", kit.NewFake().On("classifier", kit.Say("sales"))},
	} {
		model, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		t := Ticket{Text: s.ticket}
		path, err := supportGraph(kit.Traced(model, trace)).Run(ctx, &t, 12)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
		}
		fmt.Fprintln(w, "path:  ", strings.Join(path, " -> "))
		fmt.Fprintln(w, "reply: ", t.Draft)
	}

	trace.Section("wiring mistake caught before any model call")
	g := supportGraph(nil)
	g.Edges["billing"] = To[Ticket]("reveiw")
	fmt.Fprintln(w, "check:", g.Check())
	return nil
}
