// Package domain holds the autocomplete entities. It imports no other layer.
package domain

import (
	"errors"
	"strings"
	"time"
)

const (
	MaxPrefix = 50 // people rarely type more; capping bounds the lookup cost
	Results   = 5  // suggestions shown to the user
)

var (
	ErrShardDown = errors.New("all replicas of this shard are down")
	ErrNoData    = errors.New("no trie has been built yet")
)

// Suggestion is a query and how popular it is.
type Suggestion struct {
	Query string  `json:"query"`
	Score float64 `json:"score"`
}

// Better is the ranking order: higher score first, then alphabetical so that
// results are stable.
func Better(a, b Suggestion) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	return a.Query < b.Query
}

// LogEntry is one search as written to the analytics log. Weight is above 1
// when the logger samples: one kept entry stands for Weight searches.
type LogEntry struct {
	At     time.Time
	Weight int
	Query  string
}

// Normalize lowercases, keeps a-z and single spaces, and caps the length. It
// returns "" if the text has anything else (this prototype is English only).
func Normalize(s string) string {
	trailing := strings.HasSuffix(s, " ")
	s = strings.Join(strings.Fields(strings.ToLower(s)), " ")
	if trailing && s != "" {
		s += " " // "new " must not suggest "news"
	}
	for _, c := range []byte(s) {
		if c != ' ' && (c < 'a' || c > 'z') {
			return ""
		}
	}
	return s[:min(len(s), MaxPrefix)]
}
