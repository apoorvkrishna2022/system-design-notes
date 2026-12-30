// Package demo runs the grid against a simulated reader with a limited view.
package demo

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"

	"prototypes/agent-patterns/evals/needle-in-haystack/internal/domain"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/repository"
	"prototypes/agent-patterns/evals/needle-in-haystack/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const head, tail = 1500, 3000 // bytes the simulated reader "attends to"

// Fake is a simulation, not a model: it only reads the first head and last tail
// bytes of the prompt. It really does search that text for the codes.
func Fake() *kit.Fake {
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		p := r.Messages[0].Text
		doc, q, _ := strings.Cut(p, "\nQUESTION: codes for ")
		if len(doc) > head+tail {
			doc = doc[:head] + " ... " + doc[len(doc)-tail:]
		}
		var out []string
		for _, key := range strings.Split(q, ",") {
			m := regexp.MustCompile(`the ` + regexp.QuoteMeta(key) + ` code is (\d{6})`).FindStringSubmatch(doc)
			if m == nil {
				out = append(out, "NOT_FOUND")
			} else {
				out = append(out, m[1])
			}
		}
		return kit.Say(strings.Join(out, " "))(r)
	})
}

// Run prints the heat map and the harder probes.
func Run(ctx context.Context, w io.Writer, repo repository.Haystacks, opts *kit.Options) error {
	model, err := opts.Select(Fake())
	if err != nil {
		return err
	}
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	if !opts.Live {
		tr.Log("", "info", "the fake is a simulated limited-view reader (first %d + last %d bytes)", head, tail)
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20, MaxTokens: 500_000})
	m := kit.Limit(model, budget)

	tr.Section("length x depth grid (1 = found)")
	grid, err := service.Grid(ctx, m, repo)
	if err != nil {
		return err
	}
	head := "words "
	for _, d := range repo.Depths() {
		head += fmt.Sprintf(" d=%.2f", d)
	}
	fmt.Fprintln(w, head)
	var sum float64
	n := 0
	for i, row := range grid {
		line := fmt.Sprintf("%5d ", repo.Lengths()[i])
		for _, s := range row {
			line += fmt.Sprintf("   %.0f  ", s)
			sum, n = sum+s, n+1
		}
		fmt.Fprintln(w, line)
	}
	short := grid[0][len(grid[0])/2]
	tr.Log("", "naive", "one short document, one needle: %.0f", short)
	tr.Log("", "grid", "mean %.2f over %d cells; read the zero cells, not the mean", sum/float64(n), n)

	tr.Section("multi-needle, and a fact that was never planted")
	p := domain.Probe{Words: 4000, Needles: []domain.Needle{
		{Key: "vault", Value: service.Value(101), Depth: 0.05},
		{Key: "gate", Value: service.Value(102), Depth: 0.5},
		{Key: "lift", Value: service.Value(103), Depth: 0.97},
		{Key: "roof"}, // not in the document
	}}
	out, score, err := service.Ask(ctx, m, repo, p)
	if err != nil {
		return err
	}
	tr.Log("", "reply", "%s", out)
	tr.Log("", "score", "%.2f", score)
	stuffed := out + " " + service.Value(102) // a reply that sprays extra codes
	one := domain.Probe{Needles: []domain.Needle{p.Needles[1]}}
	tr.Log("", "scorer", "sprayed reply: contains=%v exact=%.0f", service.Contains(one, stuffed), service.Exact(one, stuffed))
	tr.Log("", "cost", "%s", budget)
	return nil
}
