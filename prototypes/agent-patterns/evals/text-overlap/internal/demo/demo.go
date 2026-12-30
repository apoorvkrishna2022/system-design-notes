// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"

	"prototypes/agent-patterns/evals/text-overlap/internal/domain"
	"prototypes/agent-patterns/evals/text-overlap/internal/repository"
	"prototypes/agent-patterns/evals/text-overlap/internal/service"
)

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Cases) {
	reference, candidates := repo.Reference(), repo.Candidates()
	fmt.Fprintln(w, "Reference:", reference)
	fmt.Fprintf(w, "\n%-28s %-10s %6s %8s %8s %8s\n", "candidate (scripted)", "truth", "BLEU", "R1 rec", "R2 rec", "RL F1")
	for _, c := range candidates {
		b := service.BLEU([]domain.Segment{{Cand: c.Text, Refs: []string{reference}}})
		fmt.Fprintf(w, "%-28s %-10s %6.3f %8.3f %8.3f %8.3f\n", c.Name, c.Truth, b.Score,
			service.RougeN(c.Text, reference, 1).R, service.RougeN(c.Text, reference, 2).R, service.RougeL(c.Text, reference).F)
	}
	bad := service.BLEU([]domain.Segment{{Cand: candidates[0].Text, Refs: []string{reference}}}).Score
	good := service.BLEU([]domain.Segment{{Cand: candidates[1].Text, Refs: []string{reference}}}).Score
	fmt.Fprintf(w, "\nFOOLED: the wrong answer scores BLEU %.3f, the right paraphrase %.3f.\n", bad, good)
	fmt.Fprintln(w, "Overlap measures shared words, not meaning. Add a check for the fact that matters:")
	for _, c := range candidates[:3] {
		fmt.Fprintf(w, "  %-28s says \"not approved\"/\"rejected\": %v\n", c.Name, saysRejected(c.Text))
	}

	fmt.Fprintln(w, "\nWhy the clip and the brevity penalty exist:")
	spam, ref := "the the the the the the the", "the cat is on the mat"
	m, t := service.Clipped(service.Tokens(spam), [][]string{service.Tokens(ref), service.Tokens("there is a cat on the mat")}, 1)
	fmt.Fprintf(w, "  %q: unclipped unigram precision %d/%d, clipped %d/%d\n", spam, t, t, m, t)
	tr := service.BLEU([]domain.Segment{{Cand: candidates[3].Text, Refs: []string{reference}}})
	fmt.Fprintf(w, "  truncated: unigram precision %.2f, brevity penalty %.3f, BLEU %.3f\n", tr.Precision[0], tr.BP, tr.Score)

	fmt.Fprintln(w, "\nWord order (Lin's example): reference \"police killed the gunman\"")
	for _, s := range []string{"police kill the gunman", "the gunman kill police"} {
		fmt.Fprintf(w, "  %-24s ROUGE-2 %.3f  ROUGE-L %.3f\n", s,
			service.RougeN(s, "police killed the gunman", 2).F, service.RougeL(s, "police killed the gunman").F)
	}
}

// saysRejected is a deliberately tiny code-based check for this one case; it is
// not a general negation detector.
func saysRejected(s string) bool {
	t := service.Tokens(s)
	for i, w := range t {
		if w == "rejected" || (w == "not" && i+1 < len(t) && t[i+1] == "approved") {
			return true
		}
	}
	return false
}
