// Command structured-output shows validation and repair of JSON replies.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const email = "Hi, this is Meera. Please send 2 kettles (KET-1, 1499 each) and 1 toaster (TOA-2, 2199)."

const (
	prose    = `Sure! Meera wants two kettles and a toaster.`
	badSKU   = `{"customer":"Meera","items":[{"sku":"KETTLE","quantity":2,"unit_price":1499}],"total":2998}`
	badTotal = `{"customer":"Meera","items":[{"sku":"KET-1","quantity":2,"unit_price":1499},{"sku":"TOA-2","quantity":1,"unit_price":2199}],"total":5000}`
	fenced   = "```json\n" + `{"customer":"Meera","items":[{"sku":"KET-1","quantity":2,"unit_price":1499},{"sku":"TOA-2","quantity":1,"unit_price":2199}],"total":5197}` + "\n```"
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
	for _, s := range []struct {
		title string
		fake  *kit.Fake
	}{
		{"prose, then bad enum, then wrong sum, then good (in a code fence)",
			kit.NewFake(kit.Say(prose), kit.Say(badSKU), kit.Say(badTotal), kit.Say(fenced))},
		{"never gets it right: give up instead of looping", kit.NewFake().Default(kit.Say(badTotal))},
		{"reply cut off: not repairable, stop at once", kit.NewFake(kit.StopWith(kit.StopMaxTokens, `{"customer":"Me`))},
	} {
		model, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		o, attempts, err := extract(ctx, kit.Traced(model, trace), email, 4)
		if err != nil {
			fmt.Fprintf(w, "rejected after %d attempt(s): %v\n", attempts, err)
			continue
		}
		fmt.Fprintf(w, "accepted after %d attempt(s): %+v\n", attempts, o)
	}
	return nil
}
