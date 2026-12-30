package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"slices"
	"sort"
	"sync"
)

// Post is a feed entry. Several posts may share CreatedAt.
type Post struct {
	ID        int64
	CreatedAt int64
}

// after reports whether a comes later than b in the feed (newest first, then
// highest ID). (CreatedAt, ID) is unique, so the order is total.
func after(a, b Post) bool {
	if a.CreatedAt != b.CreatedAt {
		return a.CreatedAt < b.CreatedAt
	}
	return a.ID < b.ID
}

// Page is one response. Scanned is how many rows the "database" had to touch.
type Page struct {
	Posts   []Post
	Next    string // empty on the last page
	Scanned int
}

var ErrBadCursor = errors.New("invalid cursor")

// PostRepository is implemented twice below; position is a page number's offset
// for one and an opaque cursor for the other.
type PostRepository interface {
	Insert(p Post)
	Delete(id int64)
	ByOffset(offset, limit int) Page
	ByCursor(cursor string, limit int) (Page, error)
}

// MemoryRepository keeps rows sorted in feed order, like a B-tree index on
// (created_at DESC, id DESC).
type MemoryRepository struct {
	mu   sync.RWMutex
	rows []Post
	key  []byte // signs cursors so clients cannot forge them
}

var _ PostRepository = (*MemoryRepository)(nil)

func NewMemoryRepository(key []byte) *MemoryRepository { return &MemoryRepository{key: key} }

// seek returns the index of the first row strictly after p: O(log n).
func (r *MemoryRepository) seek(p Post) int {
	return sort.Search(len(r.rows), func(i int) bool { return after(r.rows[i], p) })
}

func (r *MemoryRepository) Insert(p Post) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = slices.Insert(r.rows, r.seek(p), p)
}

func (r *MemoryRepository) Delete(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = slices.DeleteFunc(r.rows, func(p Post) bool { return p.ID == id })
}

// ByOffset models OFFSET n LIMIT m: the database reads and throws away n rows.
func (r *MemoryRepository) ByOffset(offset, limit int) Page {
	r.mu.RLock()
	defer r.mu.RUnlock()
	start := min(max(offset, 0), len(r.rows))
	end := min(start+max(limit, 0), len(r.rows))
	return Page{Posts: slices.Clone(r.rows[start:end]), Scanned: end}
}

// ByCursor models WHERE (created_at,id) < (?,?) LIMIT m: jump through the index.
func (r *MemoryRepository) ByCursor(cursor string, limit int) (Page, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	start := 0
	if cursor != "" {
		last, err := r.decode(cursor)
		if err != nil {
			return Page{}, err
		}
		start = r.seek(last) // works even if `last` has since been deleted
	}
	end := min(start+max(limit, 0), len(r.rows))
	page := Page{Posts: slices.Clone(r.rows[start:end]), Scanned: end - start}
	if end < len(r.rows) && end > start {
		page.Next = r.encode(r.rows[end-1])
	}
	return page, nil
}

func (r *MemoryRepository) sign(b []byte) []byte {
	h := hmac.New(sha256.New, r.key)
	h.Write(b)
	return h.Sum(nil)[:8]
}

// encode packs the last row's sort key; clients must treat it as opaque.
func (r *MemoryRepository) encode(p Post) string {
	b := binary.BigEndian.AppendUint64(nil, uint64(p.CreatedAt))
	b = binary.BigEndian.AppendUint64(b, uint64(p.ID))
	return base64.RawURLEncoding.EncodeToString(append(b, r.sign(b)...))
}

func (r *MemoryRepository) decode(s string) (Post, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(b) != 24 || !hmac.Equal(b[16:], r.sign(b[:16])) {
		return Post{}, ErrBadCursor
	}
	return Post{CreatedAt: int64(binary.BigEndian.Uint64(b)), ID: int64(binary.BigEndian.Uint64(b[8:]))}, nil
}
