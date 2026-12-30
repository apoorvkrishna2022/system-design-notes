package repository

import (
	"slices"
	"sync"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/skiplist"
)

// NaiveTable is the relational table without a usable ordering: updates are
// cheap, but ORDER BY sorts everything and "my rank" is SELECT COUNT(*) over
// all rows with a higher score.
type NaiveTable struct {
	mu   sync.RWMutex
	rows map[string]skiplist.Key
}

func NewNaiveTable() *NaiveTable { return &NaiveTable{rows: map[string]skiplist.Key{}} }

func (t *NaiveTable) Set(user string, score, seq int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rows[user] = skiplist.Key{Score: score, Seq: seq, User: user}
}

func (t *NaiveTable) IncrBy(user string, points, seq int64) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	score := t.rows[user].Score + points
	t.rows[user] = skiplist.Key{Score: score, Seq: seq, User: user}
	return score
}

func (t *NaiveTable) Score(user string) (int64, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	k, ok := t.rows[user]
	return k.Score, ok
}

func (t *NaiveTable) Rank(user string) (domain.Entry, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	me, ok := t.rows[user]
	if !ok {
		return domain.Entry{}, false
	}
	e := domain.Entry{User: user, Score: me.Score, Rank: 1, Position: 1}
	for _, k := range t.rows { // full table scan
		if k.Score > me.Score {
			e.Rank++
		}
		if k.Before(me) {
			e.Position++
		}
	}
	return e, true
}

func (t *NaiveTable) Range(from, n int) []domain.Entry {
	t.mu.RLock()
	all := make([]skiplist.Key, 0, len(t.rows))
	for _, k := range t.rows {
		all = append(all, k)
	}
	t.mu.RUnlock()
	slices.SortFunc(all, func(a, b skiplist.Key) int { // sort the whole table
		if a.Before(b) {
			return -1
		}
		if b.Before(a) {
			return 1
		}
		return 0
	})
	from = max(from, 1)
	lo := min(from-1, len(all))
	return withRanks(entries(all[lo:min(lo+n, len(all))]), from, t.CountAbove)
}

func (t *NaiveTable) CountAbove(score int64) (n int) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	for _, k := range t.rows {
		if k.Score > score {
			n++
		}
	}
	return n
}

func (t *NaiveTable) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.rows)
}
