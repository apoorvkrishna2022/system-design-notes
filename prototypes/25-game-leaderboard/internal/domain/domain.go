// Package domain holds the entities shared by all layers.
package domain

import "errors"

var (
	ErrNotFound     = errors.New("player not on this leaderboard")
	ErrBadSignature = errors.New("score update is not signed by a game server")
	ErrBadRequest   = errors.New("need user_id, match_id and points in 1..100")
)

// Entry is one line of a leaderboard. Rank is shared by equal scores (1,2,2,4);
// Position is unique: among equals, whoever got there first is ahead.
type Entry struct {
	User     string `json:"user_id"`
	Name     string `json:"user_name,omitempty"`
	Score    int64  `json:"score"`
	Rank     int    `json:"rank"`
	Position int    `json:"position"`
}

// Win is one finished match, the source of truth from which any leaderboard
// can be rebuilt.
type Win struct {
	MatchID string `json:"match_id"`
	User    string `json:"user_id"`
	Points  int64  `json:"points"`
	Month   string `json:"month"`
	Seq     int64  `json:"seq"` // global order, used to break ties
}
