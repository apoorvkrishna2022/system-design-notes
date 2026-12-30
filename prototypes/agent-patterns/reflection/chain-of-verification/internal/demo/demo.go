// Package demo contrasts joint self-checking with factored verification.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/chain-of-verification/internal/service"
	"prototypes/agent-patterns/reflection/internal/shared"
)

const (
	question  = "Which of the inner planets have no moons?"
	criterion = "has no natural moon"
)

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	draft := `{"items":["Mercury","Venus","Mars"]}`

	model, trace, _, err := shared.Setup(w, opts,
		kit.NewFake(kit.Say(draft), kit.Say("Yes, all three have no moons.")), 2)
	if err != nil {
		return err
	}
	trace.Section("1. Bad design: ask the model to double-check while it can see its own draft")
	first, err := kit.Ask(ctx, model, "baseline", "Be factual.", question)
	if err != nil {
		return err
	}
	if _, err = kit.Ask(ctx, model, "joint-check", "Be factual.", "Your draft: "+first+"\nIs every item right?"); err != nil {
		return err
	}
	fmt.Fprintln(w, "(scripted to show the risk CoVe targets: the error is simply repeated)")

	fake := kit.NewFake().
		On("baseline", kit.Say(draft)).
		On("planner", kit.Say(`{"questions":[{"item":"Mercury","question":"How many moons does Mercury have?"},`+
			`{"item":"Venus","question":"How many moons does Venus have?"},`+
			`{"item":"Mars","question":"How many moons does Mars have?"}]}`)).
		On("check-1", kit.Say(`{"holds":true,"evidence":"Mercury has no moons"}`)).
		On("check-2", kit.Say(`{"holds":true,"evidence":"Venus has no moons"}`)).
		On("check-3", kit.Say(`{"holds":false,"evidence":"Mars has two moons, Phobos and Deimos"}`)).
		On("reviser", kit.Say("Mercury and Venus have no moons (Mars has two)."))
	model, trace, budget, err := shared.Setup(w, opts, fake, 12)
	if err != nil {
		return err
	}
	trace.Section("2. Chain-of-Verification: each check is a fresh request")
	res, err := service.Verifier{Model: model}.Run(ctx, question, criterion)
	if err != nil {
		return err
	}
	for _, c := range res.Checks {
		fmt.Fprintf(w, "keep=%-5v %-8s %s\n", c.Kept, c.Item, c.Evidence)
	}
	fmt.Fprintf(w, "baseline: %s\nfinal:    %s\n%s\n", strings.Join(res.Baseline, ", "), res.Answer, budget)
	if strings.HasPrefix(res.Answer, "Verified: ") { // set by the code guard
		fmt.Fprintln(w, "The reviser mentioned a dropped item, so code replaced its sentence with the verified list.")
	}
	return nil
}
