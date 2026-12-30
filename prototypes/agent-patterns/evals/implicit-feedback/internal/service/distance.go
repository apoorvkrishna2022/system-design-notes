package service

import (
	"strings"
	"unicode"
)

// Levenshtein is the number of single-rune edits from a to b, by dynamic
// programming over one row: row[j] is the distance of a's prefix to b[:j].
func Levenshtein(a, b string) int {
	x, y := []rune(a), []rune(b)
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		diag := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			sub := diag
			if x[i-1] != y[j-1] {
				sub++
			}
			diag = row[j]
			row[j] = min(sub, row[j]+1, row[j-1]+1)
		}
	}
	return row[len(y)]
}

// Kept estimates how much of the answer survived the user's editing, 0..1.
func Kept(answer, final string) float64 {
	n := max(len([]rune(answer)), len([]rune(final)))
	if n == 0 {
		return 0
	}
	return 1 - float64(Levenshtein(answer, final))/float64(n)
}

// Rephrase reports whether next looks like the same question asked again:
// most words of the shorter message appear in the other.
func Rephrase(query, next string) bool {
	set := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
			m[w] = true
		}
		return m
	}
	a, b := set(query), set(next)
	both := 0
	for w := range a {
		if b[w] {
			both++
		}
	}
	n := min(len(a), len(b))
	return n > 0 && float64(both)/float64(n) >= 0.6
}
