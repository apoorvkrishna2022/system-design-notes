// Package filter holds the protections on the mail path: spam, virus and rate.
package filter

import (
	"math"
	"strings"
	"unicode"
)

// Tokenize splits text into lowercase words (used by spam filter and search).
func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Naive Bayes spam filter. It counts how often each word appears in spam and in
// wanted mail ("ham"), then asks which class makes this message more likely.
// Logs turn a product of many small probabilities into a sum, and adding one to
// every count stops an unseen word from zeroing everything.
type Spam struct {
	words [2]map[string]int // 0 = ham, 1 = spam
	total [2]int
	docs  [2]int
	vocab map[string]bool
}

// NewSpam returns a filter trained on a tiny built-in corpus.
func NewSpam() *Spam {
	f := &Spam{words: [2]map[string]int{{}, {}}, vocab: map[string]bool{}}
	for _, s := range []string{
		"win free money now click here", "free prize claim your reward now", "cheap pills limited offer buy now",
		"you won the lottery send your bank password", "urgent click this link to claim free cash",
	} {
		f.Train(s, true)
	}
	for _, s := range []string{
		"meeting moved to monday see the agenda", "can you review the design doc", "lunch tomorrow at noon",
		"attached is the quarterly report", "thanks for the notes on the project", "are we still on for the call",
	} {
		f.Train(s, false)
	}
	return f
}

// Train is not safe to call concurrently with Score.
func (f *Spam) Train(text string, spam bool) {
	c := 0
	if spam {
		c = 1
	}
	f.docs[c]++
	for _, w := range Tokenize(text) {
		f.words[c][w]++
		f.total[c]++
		f.vocab[w] = true
	}
}

// Score returns P(spam | text).
func (f *Spam) Score(text string) float64 {
	var logp [2]float64
	for c := range 2 {
		logp[c] = math.Log(float64(f.docs[c]) / float64(f.docs[0]+f.docs[1]))
		for _, w := range Tokenize(text) {
			if f.vocab[w] {
				logp[c] += math.Log(float64(f.words[c][w]+1) / float64(f.total[c]+len(f.vocab)))
			}
		}
	}
	return 1 / (1 + math.Exp(logp[0]-logp[1]))
}
