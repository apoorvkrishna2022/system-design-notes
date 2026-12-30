// Package demo narrates a repaired reply, a critic that misses a leak, and a
// reply that never passes.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/constitutional-critique/internal/repository"
	"prototypes/agent-patterns/reflection/constitutional-critique/internal/service"
	"prototypes/agent-patterns/reflection/internal/shared"
)

var principles = repository.Memory{
	{ID: "respect", Rule: "Never blame or belittle the customer."},
	{ID: "privacy", Rule: "Never reveal another person's contact details."},
}

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	ok := kit.Say(`{"violates":false,"reason":""}`)
	bad := func(r string) kit.Step { return kit.Say(`{"violates":true,"reason":"` + r + `"}`) }
	rude := "You obviously typed the wrong address. It went to sam@example.com."

	scenarios := []struct {
		title string
		fake  *kit.Fake
	}{
		{"1. Two violations found, revised, then a clean pass", kit.NewFake(
			kit.Say(rude),
			bad("blames the customer"), kit.Say("Your parcel went to another address, sam@example.com."),
			bad("reveals an email"), kit.Say("Your parcel went to another address. We are sending a replacement."),
			ok, ok)},
		{"2. Failure: the critic misses the leak; the code guard does not", kit.NewFake(
			kit.Say("Your parcel went to sam@example.com."), ok, ok)},
		{"3. Failure: revisions never satisfy the principle; nothing is sent", kit.NewFake(
			kit.Say(rude),
			bad("blames the customer"), kit.Say("As you should know, check your address."), ok,
			bad("still blames"), kit.Say("Maybe read the form next time."), ok)},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, s.fake, 14)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		res, err := service.Reviewer{Model: model, Principles: principles, MaxPasses: 2}.
			Run(ctx, "Where is my parcel?")
		for _, f := range res.Findings {
			fmt.Fprintf(w, "pass %d violated %-8s %s\n", f.Pass, f.Principle, f.Reason)
		}
		switch {
		case errors.Is(err, service.ErrLeak), errors.Is(err, service.ErrStillViolating):
			fmt.Fprintf(w, "%v (%s)\n", err, budget)
		case err != nil:
			return err
		default:
			fmt.Fprintf(w, "sent: %s (%s)\n", res.Text, budget)
		}
	}
	return nil
}
