// Package domain holds the entities of the news feed. It imports no other layer.
package domain

import "errors"

// UserID identifies a user.
type UserID string

// PostID is time-ordered (see package idgen): a bigger id is a newer post, so
// "reverse chronological" is simply "sort by id, descending".
type PostID uint64

// Post is one status update.
type Post struct {
	ID      PostID `json:"id,string"`
	Author  UserID `json:"author"`
	Content string `json:"content"`
}

// FeedItem is a post as shown in somebody's feed, with its counters.
type FeedItem struct {
	Post
	Likes     int  `json:"likes"`
	LikedByMe bool `json:"liked_by_me"`
}

// Page is one screen of a feed. Next is the cursor for the following screen.
type Page struct {
	Items []FeedItem `json:"items"`
	Next  PostID     `json:"next_cursor,string"`
}

// Errors the services return.
var (
	ErrNotFound    = errors.New("not found")
	ErrRateLimited = errors.New("posting too fast")
	ErrBadPost     = errors.New("post must be 1 to 500 bytes")
)
