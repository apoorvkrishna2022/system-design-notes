// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/ab-testing/internal/repository"
	"prototypes/agent-patterns/evals/ab-testing/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Script is the fake model: prompt B names the next step more often than A.
func Script() kit.Model {
	return kit.NewFake().
		On("A", kit.Say("Use the reset link on the sign-in page."), kit.Say("Sorry to hear that."),
			kit.Say("It should be in your email."), kit.Say("We are sad to see you go.")).
		On("B", kit.Say("Use the reset link on the sign-in page."), kit.Say("Open the refund form in your orders."),
			kit.Say("It is on the billing page."), kit.Say("We are sad to see you go."))
}

var prompts = map[string]string{
	"A": "Reply kindly to the customer.",
	"B": "Reply in one sentence naming the exact next step: reset link, refund form, billing page or settings.",
}

// Run shows the experiment, a broken split and the cost of peeking.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	tickets := repository.Tickets()
	budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
	t.Section("offline check of each variant's replies")
	ok, err := service.Replies(ctx, kit.Traced(kit.Limit(m, budget), t), prompts, tickets)
	if err != nil {
		return err
	}
	for _, tk := range tickets {
		t.Log("", "check", "%-8s names %q: A=%t B=%t", tk.ID, tk.Need, ok["A"][tk.ID], ok["B"][tk.ID])
	}
	traffic := service.Traffic{Tickets: tickets, OK: ok, GoodRate: 0.70, BadRate: 0.55}
	t.Section("online A/B test with simulated users (%.0f%% solved if the step is named, else %.0f%%)", 100*traffic.GoodRate, 100*traffic.BadRate)
	for _, n := range []int{100, 4000} {
		store := repository.NewMemory()
		traffic.Run(store, n, 0.5, 7)
		r := service.Analyze(store.Arm("A"), store.Arm("B"), 0.5)
		t.Log("", "result", "users=%d A=%d/%d (%.1f%%) B=%d/%d (%.1f%%) diff=%+.1f pts CI [%+.1f, %+.1f] p=%.4f SRM p=%.2f", n,
			r.A.Successes, r.A.Users, 100*r.A.Rate(), r.B.Successes, r.B.Users, 100*r.B.Rate(), 100*r.Diff, 100*r.Low, 100*r.High, r.P, r.SRMP)
		t.Log("", "decide", "%s", service.Decide(r))
	}

	t.Section("broken logging: 40%% of B's failures are never recorded")
	store := repository.NewMemory()
	traffic.Run(&lossy{Memory: store}, 4000, 0.5, 7)
	r := service.Analyze(store.Arm("A"), store.Arm("B"), 0.5)
	t.Log("", "result", "A users=%d B users=%d diff=%+.1f pts p=%.4f SRM p=%.6f", r.A.Users, r.B.Users, 100*r.Diff, r.P, r.SRMP)
	t.Log("", "decide", "%s", service.Decide(r))

	t.Section("peeking: A/A tests, so every 'winner' is false")
	once := service.Peek(1000, 1, 2000, 0.05, 1)
	peeking := service.Peek(1000, 20, 100, 0.05, 1)
	strict := service.Peek(1000, 20, 100, 0.05/20, 1)
	t.Log("", "false+", "one look at the end: %.1f%%", 100*once)
	t.Log("", "false+", "20 looks, stop at p<0.05: %.1f%%", 100*peeking)
	t.Log("", "false+", "20 looks, stop at p<0.05/20 (Bonferroni, conservative): %.1f%%", 100*strict)
	t.Log("", "budget", "%s", budget)
	return nil
}

// lossy drops some failed B sessions, as a client that crashes before logging
// would. The surviving data flatters B and unbalances the split.
type lossy struct {
	*repository.Memory
	n int
}

func (l *lossy) Record(id, v string, ok bool) bool {
	if v == "B" && !ok {
		l.n++
		if l.n%5 < 2 {
			return false
		}
	}
	return l.Memory.Record(id, v, ok)
}
