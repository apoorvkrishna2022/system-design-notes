// Package edge holds what sits in front of the data centers.
package edge

import (
	"sync"
	"time"
)

// CDN is one edge location: a TTL cache in front of the origin for static
// files. Production: CloudFront, Cloudflare, Akamai.
type CDN struct {
	mu         sync.Mutex
	ttl        time.Duration
	files      map[string]cdnEntry
	origin     func(path string) string
	OriginHits int
}

type cdnEntry struct {
	body    string
	expires time.Time
}

func NewCDN(ttl time.Duration, origin func(string) string) *CDN {
	return &CDN{ttl: ttl, origin: origin, files: map[string]cdnEntry{}}
}

func (c *CDN) Get(path string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.files[path]; ok && time.Now().Before(e.expires) {
		return e.body
	}
	c.OriginHits++
	body := c.origin(path)
	c.files[path] = cdnEntry{body, time.Now().Add(c.ttl)}
	return body
}
