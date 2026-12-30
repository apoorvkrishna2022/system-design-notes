// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"

	"prototypes/agent-patterns/evals/classification-f1/internal/repository"
	"prototypes/agent-patterns/evals/classification-f1/internal/service"
)

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Tickets) {
	labels, gold, runs := repo.Labels(), repo.Gold(), repo.Runs()
	fmt.Fprintln(w, "Ticket routing, 100 gold-labelled tickets. Replies are scripted, not from a model.")
	for _, m := range runs {
		cm, _ := service.Confusion(labels, gold, m.Replies)
		r := cm.Evaluate()
		fmt.Fprintf(w, "\n== %s ==\nconfusion matrix (rows = truth, columns = predicted)\n%-10s", m.Name, "")
		for _, l := range append(append([]string{}, labels...), service.Invalid) {
			fmt.Fprintf(w, "%10s", l)
		}
		fmt.Fprintln(w)
		for i, l := range labels {
			fmt.Fprintf(w, "%-10s", l)
			for _, c := range cm.Count[i] {
				fmt.Fprintf(w, "%10d", c)
			}
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%-10s %9s %9s %9s %8s\n", "class", "precision", "recall", "F1", "support")
		row := func(n string, s service.Score) {
			fmt.Fprintf(w, "%-10s %9.3f %9.3f %9.3f %8d\n", n, s.Precision, s.Recall, s.F1, s.Support)
		}
		for i, l := range labels {
			row(l, r.PerClass[i])
		}
		row("macro", r.Macro)
		row("micro", r.Micro)
		row("weighted", r.Weighted)
		fmt.Fprintf(w, "accuracy %.3f\n", r.Accuracy)
	}
	a, _ := service.Confusion(labels, gold, runs[0].Replies)
	b, _ := service.Confusion(labels, gold, runs[1].Replies)
	ra, rb := a.Evaluate(), b.Evaluate()
	fmt.Fprintf(w, "\nFOOLED: by accuracy lazy=%.3f beats careful=%.3f, yet lazy finds %.0f%% of security tickets and careful %.0f%%.\n",
		ra.Accuracy, rb.Accuracy, 100*ra.PerClass[2].Recall, 100*rb.PerClass[2].Recall)
	fmt.Fprintf(w, "Macro F1 gets the order right: lazy %.3f, careful %.3f.\n", ra.Macro.F1, rb.Macro.F1)
}
