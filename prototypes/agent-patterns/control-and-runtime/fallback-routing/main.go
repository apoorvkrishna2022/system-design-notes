// Command fallback-routing shows model cascades, routing and fallback.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

type labelled struct {
	doc  string
	want Totals // the human label, used only to score the policies
}

var invoices = []labelled{
	{"Invoice A subtotal 100 tax 18 total 118", Totals{100, 18, 118}},
	{"Invoice B subtotal 250 tax 45 total 295", Totals{250, 45, 295}},
	{"Invoice C list 500 discount 100 subtotal 400 tax 72 total 472", Totals{400, 72, 472}},
	{"Invoice D PREVIOUS PAID subtotal 900 tax 162 total 1062 NOW subtotal 200 tax 36 total 236", Totals{200, 36, 236}},
}

// The fakes differ only in how they fail. The weak one grabs the first number
// after each label, and confuses list price with subtotal.
func readTotals(doc string, careful bool) string {
	if careful {
		if i := strings.Index(doc, "NOW "); i >= 0 {
			doc = doc[i:]
		}
	}
	f := strings.Fields(doc)
	get := func(label string) string {
		for i := 0; i+1 < len(f); i++ {
			if f[i] == label {
				return f[i+1]
			}
		}
		return "0"
	}
	sub := get("subtotal")
	if !careful && get("list") != "0" {
		sub = get("list")
	}
	return fmt.Sprintf(`{"subtotal":%s,"tax":%s,"total":%s}`, sub, get("tax"), get("total"))
}

func reader(careful bool) kit.Step {
	return func(req kit.Request) (*kit.Response, error) {
		return kit.Say(readTotals(req.Messages[0].Text, careful))(req)
	}
}

// tiers builds fresh cheap and strong tiers. With -live they are two real
// models of different price.
func tiers(opts *kit.Options) (cheap, strong *Tier, err error) {
	mk := func(name, liveModel string, in, out float64, fake kit.Model) (*Tier, error) {
		o := *opts
		o.Model = liveModel
		m, err := o.Select(fake)
		return &Tier{name, m, in, out, &Breaker{Threshold: 2, Cooldown: time.Minute, Now: time.Now}}, err
	}
	if cheap, err = mk("cheap", "claude-haiku-5-5", 1, 5, kit.NewFake().Default(reader(false))); err != nil {
		return
	}
	strong, err = mk("strong", opts.Model, 10, 50, kit.NewFake().Default(reader(true)))
	return
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

type score struct {
	policy  string
	correct int
	meter   Meter
}

func compare(ctx context.Context, opts *kit.Options, trace *kit.Trace) ([]score, error) {
	parseOnly := func(_, reply string) (t Totals, err error) { // checks format, not sense
		err = json.Unmarshal([]byte(reply), &t)
		return t, err
	}
	cheap, strong, err := tiers(opts)
	if err != nil {
		return nil, err
	}
	policies := []struct {
		name  string
		tiers func(doc string) []*Tier
		check func(string, string) (Totals, error)
	}{
		{"always strong", func(string) []*Tier { return []*Tier{strong} }, verify},
		{"cheap, parse-only check", func(string) []*Tier { return []*Tier{cheap, strong} }, parseOnly},
		{"cascade with verifier", func(string) []*Tier { return []*Tier{cheap, strong} }, verify},
		{"route, then cascade", func(d string) []*Tier { return route(d, cheap, strong) }, verify},
	}
	var out []score
	for _, p := range policies {
		trace.Section("%s", p.name)
		s := score{policy: p.name}
		for _, inv := range invoices {
			got, err := cascade(ctx, p.tiers(inv.doc), &s.meter, trace, inv.doc, p.check)
			if err == nil && got == inv.want {
				s.correct++
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// outage shows fallback and the circuit breaker with a failing primary.
func outage(ctx context.Context, opts *kit.Options, trace *kit.Trace, w io.Writer) error {
	now := time.Unix(0, 0)
	down := kit.Fail(errors.New("503 overloaded"))
	primary, err := opts.Select(kit.NewFake(down, down).Default(reader(true)))
	if err != nil {
		return err
	}
	backup, err := opts.Select(kit.NewFake().Default(reader(true)))
	if err != nil {
		return err
	}
	clock := func() time.Time { return now }
	chain := []*Tier{
		{Name: "primary", Model: primary, Breaker: &Breaker{Threshold: 2, Cooldown: 30 * time.Second, Now: clock}},
		{Name: "backup", Model: backup, Breaker: &Breaker{Threshold: 2, Cooldown: 30 * time.Second, Now: clock}},
	}
	var meter Meter
	for i := range 4 {
		if i == 3 {
			now = now.Add(31 * time.Second)
			fmt.Fprintln(w, "-- 31 seconds later --")
		}
		if _, err := cascade(ctx, chain, &meter, trace, invoices[0].doc, verify); err != nil {
			fmt.Fprintln(w, "stopped:", err)
		}
	}
	fmt.Fprintf(w, "4 requests took %d model calls\n", meter.Calls)
	return nil
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	scores, err := compare(ctx, opts, trace)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\n%-26s %8s %6s %12s\n", "policy", "correct", "calls", "cost (USD)")
	for _, s := range scores {
		fmt.Fprintf(w, "%-26s %5d/%d %6d %12.6f\n", s.policy, s.correct, len(invoices), s.meter.Calls, s.meter.Cost)
	}
	trace.Section("primary outage: fallback and circuit breaker")
	return outage(ctx, opts, trace, w)
}
