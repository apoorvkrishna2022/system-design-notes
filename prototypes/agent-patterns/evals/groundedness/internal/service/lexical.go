package service

import (
	"strings"
	"unicode"

	"prototypes/agent-patterns/evals/groundedness/internal/domain"
)

var stop = map[string]bool{"the": true, "a": true, "an": true, "is": true, "are": true, "of": true,
	"in": true, "to": true, "with": true, "does": true, "do": true, "per": true, "within": true}

var negations = map[string]bool{"not": true, "no": true, "never": true, "without": true}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Sentences splits on full stops. Good enough for these fixtures; decimals and
// abbreviations would need a real splitter.
func Sentences(s string) []string {
	var out []string
	for _, p := range strings.SplitAfter(s, ".") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Overlap is the fraction of the content words of claim that occur in text.
func Overlap(claim, text string) float64 {
	have := map[string]bool{}
	for _, w := range words(text) {
		have[w] = true
	}
	n, hit := 0, 0
	for _, w := range words(claim) {
		if stop[w] || negations[w] {
			continue
		}
		n++
		if have[w] {
			hit++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(hit) / float64(n)
}

// Lexical checks a claim against its best source sentence. Word overlap alone
// cannot see a changed number or a flipped "not", so both are checked apart.
func Lexical(claim, source string) domain.Verdict {
	best, score := "", 0.0
	for _, s := range Sentences(source) {
		if o := Overlap(claim, s); o > score {
			best, score = s, o
		}
	}
	if score < 0.6 {
		return domain.Verdict{Reason: "no source sentence covers it"}
	}
	have, negSrc, negClaim := map[string]bool{}, false, false
	for _, w := range words(best) {
		have[w] = true
		negSrc = negSrc || negations[w]
	}
	for _, w := range words(claim) {
		negClaim = negClaim || negations[w]
		if unicode.IsDigit([]rune(w)[0]) && !have[w] {
			return domain.Verdict{Evidence: best, Reason: "number " + w + " is not in the evidence"}
		}
	}
	if negSrc != negClaim {
		return domain.Verdict{Evidence: best, Reason: "negation differs from the evidence"}
	}
	return domain.Verdict{Supported: true, Evidence: best, Reason: "covered"}
}
