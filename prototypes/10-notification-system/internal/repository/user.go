package repository

import (
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/lru"
)

// UserRepository stores contact info, device tokens and settings.
type UserRepository interface {
	Get(id string) (domain.User, bool)
	// Update applies change to a user, creating it if needed.
	Update(id string, change func(*domain.User))
}

// MemoryUsers is the "database". Reads counts queries so that the effect of
// the cache in front of it is visible.
type MemoryUsers struct {
	mu    sync.Mutex
	users map[string]domain.User
	Reads atomic.Int64
}

// NewMemoryUsers returns an empty user table.
func NewMemoryUsers() *MemoryUsers { return &MemoryUsers{users: map[string]domain.User{}} }

// clone stops callers from changing stored data through shared slices or maps.
func clone(u domain.User) domain.User {
	u.Devices = slices.Clone(u.Devices)
	u.OptOut = maps.Clone(u.OptOut)
	if u.OptOut == nil {
		u.OptOut = map[string]bool{}
	}
	return u
}

func (db *MemoryUsers) Get(id string) (domain.User, bool) {
	db.Reads.Add(1)
	db.mu.Lock()
	defer db.mu.Unlock()
	u, ok := db.users[id]
	return clone(u), ok
}

func (db *MemoryUsers) Update(id string, change func(*domain.User)) {
	db.mu.Lock()
	defer db.mu.Unlock()
	u := clone(db.users[id])
	u.ID = id
	change(&u)
	db.users[id] = u
}

// CachedUsers is cache-aside: look in the cache, on a miss read the database
// and remember the answer; on every write, delete the cached copy. It has the
// same interface as the database, so the services cannot tell the difference.
type CachedUsers struct {
	db    UserRepository
	cache *lru.LRU
	mu    sync.Mutex // orders cache fills against writes, so no stale refill
}

// NewCachedUsers puts a cache in front of db.
func NewCachedUsers(db UserRepository) *CachedUsers {
	return &CachedUsers{db: db, cache: lru.NewLRU(10000, time.Minute, time.Now)}
}

func (c *CachedUsers) Get(id string) (domain.User, bool) {
	if v, ok := c.cache.Get(id); ok {
		return clone(v.(domain.User)), true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	u, ok := c.db.Get(id)
	if ok {
		c.cache.Put(id, u)
	}
	return clone(u), ok
}

func (c *CachedUsers) Update(id string, change func(*domain.User)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.db.Update(id, change)
	c.cache.Delete(id)
}
