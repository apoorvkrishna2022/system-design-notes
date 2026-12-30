// Package service holds the hand-written BLEU and ROUGE.
package service

import (
	"math"
	"strings"
	"unicode"

	"prototypes/agent-patterns/evals/text-overlap/internal/domain"
)

// Tokens lower-cases and splits on anything that is not a letter or digit.
// Scores from different tokenizers are not comparable, so a real report must
// say which one it used.
func Tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// ngrams counts every run of n consecutive tokens.
func ngrams(t []string, n int) map[string]int {
	m := map[string]int{}
	for i := 0; i+n <= len(t); i++ {
		m[strings.Join(t[i:i+n], " ")]++
	}
	return m
}

// Clipped returns (matches, total): each candidate n-gram is credited at most
// as often as it appears in the single reference that has the most of it.
// Without the clip, repeating one common word scores 100%.
func Clipped(cand []string, refs [][]string, n int) (match, total int) {
	max := map[string]int{}
	for _, r := range refs {
		for g, c := range ngrams(r, n) {
			if c > max[g] {
				max[g] = c
			}
		}
	}
	for g, c := range ngrams(cand, n) {
		total += c
		match += min(c, max[g])
	}
	return match, total
}

// BLEUResult keeps the parts so the score can be explained.
type BLEUResult struct {
	Precision         [4]float64
	BP, Score         float64
	CandLen, RefLen   int
	Matches, Possible [4]int
}

// BLEU is corpus BLEU-4 with uniform weights and no smoothing: counts are
// pooled over all segments BEFORE dividing.
func BLEU(segs []domain.Segment) BLEUResult {
	var res BLEUResult
	for _, s := range segs {
		c := Tokens(s.Cand)
		var refs [][]string
		best := -1
		for _, r := range s.Refs {
			t := Tokens(r)
			refs = append(refs, t)
			// effective reference length: closest to the candidate, shorter on a tie
			d, bd := abs(len(t)-len(c)), abs(best-len(c))
			if best < 0 || d < bd || (d == bd && len(t) < best) {
				best = len(t)
			}
		}
		res.CandLen += len(c)
		res.RefLen += max(best, 0)
		for n := 1; n <= 4; n++ {
			m, t := Clipped(c, refs, n)
			res.Matches[n-1] += m
			res.Possible[n-1] += t
		}
	}
	if res.CandLen == 0 {
		return res
	}
	// Brevity penalty: precision alone rewards saying very little.
	res.BP = 1
	if res.CandLen < res.RefLen {
		res.BP = math.Exp(1 - float64(res.RefLen)/float64(res.CandLen))
	}
	logSum := 0.0
	for i := range res.Precision {
		if res.Matches[i] == 0 {
			// geometric mean: one empty order zeroes the score
			for j := i; j < 4; j++ {
				res.Precision[j] = ratio(res.Matches[j], res.Possible[j])
			}
			return res
		}
		res.Precision[i] = ratio(res.Matches[i], res.Possible[i])
		logSum += math.Log(res.Precision[i]) / 4
	}
	res.Score = res.BP * math.Exp(logSum)
	return res
}

// PRF is precision, recall and their harmonic mean.
type PRF struct{ P, R, F float64 }

func prf(match, candTotal, refTotal int) PRF {
	p, r := ratio(match, candTotal), ratio(match, refTotal)
	if p+r == 0 {
		return PRF{}
	}
	return PRF{p, r, 2 * p * r / (p + r)}
}

// RougeN is n-gram overlap against one reference; recall is the classic figure.
func RougeN(cand, ref string, n int) PRF {
	c, r := Tokens(cand), Tokens(ref)
	m, ct := Clipped(c, [][]string{r}, n)
	return prf(m, ct, max(len(r)-n+1, 0))
}

// RougeL uses the longest common subsequence: words in the same order, gaps allowed.
func RougeL(cand, ref string) PRF {
	c, r := Tokens(cand), Tokens(ref)
	return prf(lcs(c, r), len(c), len(r))
}

// lcs is the textbook dynamic program, kept to two rows.
func lcs(a, b []string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for _, x := range a {
		for j, y := range b {
			if x == y {
				cur[j+1] = prev[j] + 1
			} else {
				cur[j+1] = max(prev[j+1], cur[j])
			}
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func abs(x int) int { return max(x, -x) }
