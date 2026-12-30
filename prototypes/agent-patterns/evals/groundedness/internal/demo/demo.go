// Package demo narrates the groundedness check.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/groundedness/internal/repository"
	"prototypes/agent-patterns/evals/groundedness/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// ScriptedJudge replays fixed verdicts. It deliberately makes one mistake: it
// "supports" the encryption claim with a quote it invented.
func ScriptedJudge() kit.Model {
	quotes := map[string]string{
		"costs 10 dollars":  "The Basic plan costs 10 dollars per month.",
		"kept in Frankfurt": "Data is stored in Frankfurt.",
		"encrypted":         "All data is encrypted with customer keys.",
	}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		_, claim, _ := strings.Cut(req.Messages[0].Text, "CLAIM: ")
		for k, q := range quotes {
			if strings.Contains(claim, k) {
				return kit.Say(fmt.Sprintf(`{"supported":true,"quote":%q}`, q))(req)
			}
		}
		return kit.Say(`{"supported":false,"quote":""}`)(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Cases) error {
	live, err := opts.Select(ScriptedJudge())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
	model := sample(kit.Limit(live, budget), w, 2)
	fmt.Fprintln(w, opts.Banner())
	if !opts.Live {
		fmt.Fprintln(w, "judge verdicts below are scripted")
	}
	for _, c := range repo.All() {
		var answer []string
		for _, cl := range c.Claims {
			answer = append(answer, cl.Text)
		}
		fmt.Fprintf(w, "\nSOURCE: %s\n", c.Source)
		fmt.Fprintf(w, "\n1) NAIVE: word overlap of the whole answer with the source = %.2f -> looks grounded\n",
			service.Overlap(strings.Join(answer, " "), c.Source))
		fmt.Fprintln(w, "\n2) Claim by claim (claims are given; a real system splits them with a model)")
		var lex, jud service.Score
		bad := 0
		for _, cl := range c.Claims {
			l := service.Lexical(cl.Text, c.Source)
			j, err := service.Judge(ctx, model, cl.Text, c.Source)
			if err != nil {
				return err
			}
			lex.Add(cl.Supported, l.Supported)
			jud.Add(cl.Supported, j.Supported)
			if !j.Supported {
				bad++
			}
			fmt.Fprintf(w, "  claim: %s\n    human=%v lexical=%v (%s)\n    judge=%v (%s)\n", cl.Text, cl.Supported, l.Supported, l.Reason, j.Supported, j.Reason)
		}
		fmt.Fprintf(w, "\nhallucination detection   precision  recall\n  lexical rules           %.2f       %.2f\n  model judge + quotes    %.2f       %.2f\n",
			lex.Precision(), lex.Recall(), jud.Precision(), jud.Recall())
		fmt.Fprintf(w, "action on this answer: %s (%d of %d claims unsupported)\n", service.Action(bad, len(c.Claims)), bad, len(c.Claims))
	}
	fmt.Fprintln(w, budget)
	return nil
}
