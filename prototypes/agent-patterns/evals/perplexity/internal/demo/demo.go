// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/perplexity/internal/domain"
	"prototypes/agent-patterns/evals/perplexity/internal/repository"
	"prototypes/agent-patterns/evals/perplexity/internal/service"
)

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Corpus) {
	train, heldOut := repo.Train(), repo.HeldOut()
	m := service.Train(train, 0.1, 1)
	fmt.Fprintln(w, "Bigram model trained in-process on 8 sentences; no LLM is called.")
	fmt.Fprintf(w, "\nheld-out perplexity %.2f\n", m.Perplexity(heldOut...))
	fmt.Fprintf(w, "shuffled words      %.2f\n", m.Perplexity("invalid the an request returned server", "timeout a the sent client"))

	s := heldOut[1]
	fmt.Fprintf(w, "\nper-token view of %q\n", s)
	prev := domain.BOS
	for _, word := range m.Tokens(s) {
		fmt.Fprintf(w, "  P(%-8s| %-8s) = %.3f\n", word, prev, m.Prob(prev, word))
		prev = word
	}

	fmt.Fprintln(w, "\nFOOLED 1: low perplexity means predictable, not correct or useful.")
	for _, c := range []string{"please try again later", "the client is healthy", "the server returned a request"} {
		fmt.Fprintf(w, "  %-32q %.2f\n", c, m.Perplexity(c))
	}
	fmt.Fprintf(w, "  the stock phrase answers nothing and scores best; the true-or-not of the others is invisible.\n")

	fmt.Fprintln(w, "\nFOOLED 2: a smaller vocabulary \"improves\" perplexity.")
	hard := strings.Join(heldOut, " ")
	for _, minCount := range []int{1, 3, 100} {
		v := service.Train(train, 0.1, minCount)
		unknown := 0
		for _, word := range v.Tokens(hard) {
			if word == domain.UNK {
				unknown++
			}
		}
		fmt.Fprintf(w, "  minCount=%-3d vocab=%-3d <unk> tokens=%-2d perplexity=%.2f\n", minCount, v.VocabSize(), unknown, v.Perplexity(heldOut...))
	}
	fmt.Fprintln(w, "  At minCount=100 every word is <unk>: the model knows nothing yet scores best.")
	fmt.Fprintln(w, "  Only compare perplexity across models with the same tokenizer, vocabulary and test set.")

	unseen := "the server sent an error" // "server sent" never occurs in training
	fmt.Fprintf(w, "\nSmoothing: %q contains a bigram never seen in training. As k -> 0 it ruins the score.\n", unseen)
	for _, k := range []float64{1e-9, 0.1, 1} {
		m := service.Train(train, k, 1)
		fmt.Fprintf(w, "  k=%-6g held-out %5.2f   with the unseen bigram %7.2f\n", k, m.Perplexity(heldOut...), m.Perplexity(unseen))
	}
	fmt.Fprintln(w, "  Too little smoothing fails on new text; too much blurs what was learned. Pick k on held-out data.")
}
