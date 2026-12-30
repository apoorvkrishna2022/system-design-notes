package service

import (
	"math"
	"strings"
	"unicode"
)

// Metric scores how alike two texts are, from 0 to 1.
type Metric struct {
	Name  string
	Score func(a, b string) float64
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func counts(items []string) map[string]float64 {
	m := map[string]float64{}
	for _, w := range items {
		m[w]++
	}
	return m
}

// Cosine is the angle between two sparse vectors: 1 means same direction, so
// length does not matter, only the mix of terms.
func Cosine(a, b map[string]float64) float64 {
	var dot, na, nb float64
	for k, v := range a {
		dot += v * b[k]
		na += v * v
	}
	for _, v := range b {
		nb += v * v
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

// TFIDF weighs words that are rare across the corpus more than words such as
// "the", which appear everywhere and say little.
func TFIDF(corpus []string) Metric {
	df := map[string]float64{}
	for _, d := range corpus {
		for w := range counts(words(d)) {
			df[w]++
		}
	}
	vec := func(s string) map[string]float64 {
		v := counts(words(s))
		for w := range v {
			v[w] *= math.Log(float64(len(corpus)+1)/(df[w]+1)) + 1 // smoothed
		}
		return v
	}
	return Metric{"tfidf-cosine", func(a, b string) float64 { return Cosine(vec(a), vec(b)) }}
}

// Trigram compares overlapping 3-character pieces, so it tolerates typos and
// word endings.
func Trigram() Metric {
	grams := func(s string) map[string]float64 {
		r := []rune(" " + strings.Join(words(s), " ") + " ")
		var g []string
		for i := 0; i+3 <= len(r); i++ {
			g = append(g, string(r[i:i+3]))
		}
		return counts(g)
	}
	return Metric{"trigram-cosine", func(a, b string) float64 { return Cosine(grams(a), grams(b)) }}
}

// TokenF1 is the harmonic mean of the share of words each side has in common.
func TokenF1() Metric {
	return Metric{"token-f1", func(a, b string) float64 {
		x, y := counts(words(a)), counts(words(b))
		var common, nx, ny float64
		for w, n := range x {
			common += min(n, y[w])
			nx += n
		}
		for _, n := range y {
			ny += n
		}
		if common == 0 {
			return 0
		}
		p, r := common/ny, common/nx
		return 2 * p * r / (p + r)
	}}
}

var negators = map[string]bool{"not": true, "no": true, "never": true, "cannot": true, "without": true}

// Guard reports a hard mismatch that word overlap barely notices: one side
// negates and the other does not, or the numbers differ. It is a crude rule,
// not language understanding.
func Guard(a, b string) string {
	negated := func(s string) bool {
		for _, w := range words(s) {
			if negators[w] {
				return true
			}
		}
		return false
	}
	numbers := func(s string) string {
		var n []string
		for _, w := range words(s) {
			if unicode.IsDigit([]rune(w)[0]) {
				n = append(n, w)
			}
		}
		return strings.Join(n, ",")
	}
	if negated(a) != negated(b) {
		return "negation differs"
	}
	if numbers(a) != numbers(b) {
		return "numbers differ"
	}
	return ""
}

// Guarded zeroes a metric's score when the guard fires.
func Guarded(m Metric) Metric {
	return Metric{m.Name + "+guard", func(a, b string) float64 {
		if Guard(a, b) != "" {
			return 0
		}
		return m.Score(a, b)
	}}
}
