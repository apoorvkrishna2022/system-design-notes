// Package repository holds the storage choices the chapter compares. All
// leaderboard stores satisfy one interface, so they can be swapped.
package repository

import "prototypes/25-game-leaderboard/internal/domain"

// Leaderboard is one month's ranking. The comments name the Redis command.
type Leaderboard interface {
	IncrBy(user string, points, seq int64) int64 // ZINCRBY, atomic
	Set(user string, score, seq int64)           // ZADD
	Score(user string) (int64, bool)             // ZSCORE
	Rank(user string) (domain.Entry, bool)       // ZREVRANK
	Range(from, n int) []domain.Entry            // ZREVRANGE, from = position >= 1
	CountAbove(score int64) int                  // ZCOUNT (score +inf
	Len() int                                    // ZCARD
}

// withRanks fills Position and the shared Rank for consecutive entries that
// start at position from.
func withRanks(es []domain.Entry, from int, countAbove func(int64) int) []domain.Entry {
	for i := range es {
		es[i].Position = from + i
		switch {
		case i == 0:
			es[i].Rank = countAbove(es[i].Score) + 1
		case es[i].Score == es[i-1].Score:
			es[i].Rank = es[i-1].Rank
		default:
			es[i].Rank = from + i
		}
	}
	return es
}
