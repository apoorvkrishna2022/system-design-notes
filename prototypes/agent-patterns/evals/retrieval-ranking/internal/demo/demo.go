// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/retrieval-ranking/internal/domain"
	"prototypes/agent-patterns/evals/retrieval-ranking/internal/repository"
	"prototypes/agent-patterns/evals/retrieval-ranking/internal/service"
)

const k = 5

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Runs) {
	queries, systems := repo.Queries(), repo.Systems()
	hit := func(r []string, j domain.Judgments) float64 { return service.Hit(r, j, k) }
	mrr := func(r []string, j domain.Judgments) float64 { return service.ReciprocalRank(r, j, k) }
	nl := func(r []string, j domain.Judgments) float64 { return service.NDCG(r, j, k, service.Linear) }
	ne := func(r []string, j domain.Judgments) float64 { return service.NDCG(r, j, k, service.Exponential) }

	fmt.Fprintln(w, "3 judged queries; ranked lists are hand-written fixtures, no model or index is run.")
	fmt.Fprintf(w, "\n%-20s %7s %7s %9s %9s\n", "retriever", "hit@5", "MRR@5", "nDCG@5", "nDCG exp")
	for _, s := range systems {
		fmt.Fprintf(w, "%-20s %7.3f %7.3f %9.3f %9.3f\n", s.Name, service.Mean(queries, s.Runs, hit), service.Mean(queries, s.Runs, mrr),
			service.Mean(queries, s.Runs, nl), service.Mean(queries, s.Runs, ne))
	}
	fmt.Fprintln(w, "\nFOOLED (hit@5): all three look identical, although \"buried\" puts the answer last.")
	fmt.Fprintln(w, "FOOLED (MRR): \"weaker hit first\" ties with \"good order\": MRR stops at the first relevant")
	fmt.Fprintln(w, "document and ignores grades and everything missed. nDCG separates them.")

	q := queries[0]
	poor := []string{"c", "x", "y", "z", "w"}
	fmt.Fprintf(w, "\nIdeal-DCG bug, query %q, returned [%s]:\n", q.Text, strings.Join(poor, " "))
	onlyRetrieved := domain.Judgments{"c": q.Judged["c"]}
	fmt.Fprintf(w, "  ideal built from returned docs only: %.3f (looks perfect)\n", service.NDCG(poor, onlyRetrieved, k, service.Linear))
	fmt.Fprintf(w, "  ideal built from all judgments:      %.3f\n", service.NDCG(poor, q.Judged, k, service.Linear))

	dup := []string{"a", "a", "a", "a", "a"}
	raw := service.DCG([]int{3, 3, 3, 3, 3}, k, service.Linear) / service.DCG([]int{3, 2, 2}, k, service.Linear)
	fmt.Fprintf(w, "\nDuplicate results: counting repeats gives nDCG %.3f (>1); after de-duplication %.3f.\n",
		raw, service.NDCG(dup, q.Judged, k, service.Linear))
}
