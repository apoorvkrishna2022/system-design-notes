package repository

// "URL seen?" two ways. Neither is locked: the crawler calls it under its own
// lock.

import (
	"encoding/json"

	"prototypes/09-web-crawler/internal/bloom"
)

// ExactSeen is precise and grows with every URL.
type ExactSeen map[string]bool

func (s ExactSeen) Contains(u string) bool  { return s[u] }
func (s ExactSeen) Add(u string)            { s[u] = true }
func (s ExactSeen) Export() ([]byte, error) { return json.Marshal(s) }
func (s ExactSeen) Import(b []byte) error   { return json.Unmarshal(b, &s) }

// BloomSeen is tiny and fixed in size, but now and then claims to have seen a
// new URL, and that page is then never crawled.
type BloomSeen struct{ Filter *bloom.Filter }

func (s BloomSeen) Contains(u string) bool  { return s.Filter.MayContain(u) }
func (s BloomSeen) Add(u string)            { s.Filter.Add(u) }
func (s BloomSeen) Export() ([]byte, error) { return json.Marshal(s.Filter) }
func (s BloomSeen) Import(b []byte) error   { return json.Unmarshal(b, s.Filter) }
