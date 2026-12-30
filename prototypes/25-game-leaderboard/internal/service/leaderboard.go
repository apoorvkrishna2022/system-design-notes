// Package service is the leaderboard business logic: it accepts wins only from
// game servers, applies each match once, and answers ranking queries.
package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/lru"
	"prototypes/25-game-leaderboard/internal/repository"
)

// Leaderboards keeps one board per month over a shared ledger of wins.
type Leaderboards struct {
	mu       sync.Mutex
	wins     repository.WinRepository
	users    repository.UserRepository
	newBoard func() repository.Leaderboard
	boards   map[string]repository.Leaderboard
	secret   []byte
	Names    *lru.Cache[string, string] // profile cache for popular players
}

func New(wins repository.WinRepository, users repository.UserRepository, newBoard func() repository.Leaderboard, secret []byte) *Leaderboards {
	return &Leaderboards{wins: wins, users: users, newBoard: newBoard, secret: secret,
		boards: map[string]repository.Leaderboard{}, Names: lru.New[string, string](1000)}
}

// Sign is what the trusted game server does. The player's phone never holds
// the secret, so it cannot invent wins (the chapter's man-in-the-middle case).
func Sign(secret []byte, w domain.Win) string {
	m := hmac.New(sha256.New, secret)
	b, _ := json.Marshal([]any{w.MatchID, w.User, w.Points, w.Month}) // unambiguous encoding
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

// Board returns the leaderboard of a month. An unknown month yields an empty
// board that is not kept, so queries cannot make the server allocate memory.
func (s *Leaderboards) Board(month string) repository.Leaderboard {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b := s.boards[month]; b != nil {
		return b
	}
	return s.newBoard()
}

func (s *Leaderboards) board(month string) repository.Leaderboard {
	b := s.boards[month]
	if b == nil {
		b = s.newBoard()
		s.boards[month] = b
	}
	return b
}

// Submit records a signed win. A redelivered match changes nothing.
func (s *Leaderboards) Submit(w domain.Win, signature string) (score int64, duplicate bool, err error) {
	if w.User == "" || w.MatchID == "" || w.Month == "" || w.Points < 1 || w.Points > 100 {
		return 0, false, domain.ErrBadRequest
	}
	if !hmac.Equal([]byte(signature), []byte(Sign(s.secret, w))) {
		return 0, false, domain.ErrBadSignature
	}
	s.mu.Lock() // ledger order must equal apply order, or rebuild would differ
	defer s.mu.Unlock()
	stored, fresh, err := s.wins.Record(w)
	if err != nil {
		return 0, false, err
	}
	board := s.board(stored.Month)
	if !fresh {
		score, _ = board.Score(stored.User)
		return score, true, nil
	}
	return board.IncrBy(stored.User, stored.Points, stored.Seq), false, nil
}

// Rebuild replays the ledger into fresh boards (after losing the cache tier).
func (s *Leaderboards) Rebuild() (replayed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.boards = map[string]repository.Leaderboard{}
	for _, w := range s.wins.All() {
		s.board(w.Month).IncrBy(w.User, w.Points, w.Seq)
		replayed++
	}
	return replayed
}

func (s *Leaderboards) named(es []domain.Entry) []domain.Entry {
	for i := range es {
		name, ok := s.Names.Get(es[i].User)
		if !ok {
			name = s.users.Name(es[i].User)
			s.Names.Put(es[i].User, name)
		}
		es[i].Name = name
	}
	return es
}

// Top returns the first n players.
func (s *Leaderboards) Top(month string, n int) []domain.Entry {
	return s.named(s.Board(month).Range(1, n))
}

// Player returns one player's rank.
func (s *Leaderboards) Player(month, user string) (domain.Entry, error) {
	e, ok := s.Board(month).Rank(user)
	if !ok {
		return e, domain.ErrNotFound
	}
	return s.named([]domain.Entry{e})[0], nil
}

// Around returns the players k places above and below (the chapter uses 4).
func (s *Leaderboards) Around(month, user string, k int) ([]domain.Entry, error) {
	b := s.Board(month)
	e, ok := b.Rank(user)
	if !ok {
		return nil, domain.ErrNotFound
	}
	from := max(1, e.Position-k)
	return s.named(b.Range(from, e.Position+k-from+1)), nil
}

// Percentiles is the periodic job for huge boards: publish score thresholds so
// a player can be told "top 10%" without computing an exact rank.
func (s *Leaderboards) Percentiles(month string, pcts []int) map[int]int64 {
	b := s.Board(month)
	n, out := b.Len(), map[int]int64{}
	for _, p := range pcts {
		if es := b.Range(max(1, n*(100-p)/100), 1); len(es) == 1 {
			out[p] = es[0].Score
		}
	}
	return out
}
