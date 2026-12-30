package main

import "fmt"

// Small optional dependencies of a URL lookup service.
type (
	Cache interface {
		Get(string) (string, bool)
		Put(k, v string)
	}
	Metrics interface{ Inc(name string) }
)

// The null objects: valid implementations that do nothing. A no-op cache
// always misses, which is a truthful answer.
type NoCache struct{}

func (NoCache) Get(string) (string, bool) { return "", false }
func (NoCache) Put(string, string)        {}

type NoMetrics struct{}

func (NoMetrics) Inc(string) {}

// Real implementations (single goroutine).
type MapCache map[string]string

func (c MapCache) Get(k string) (string, bool) { v, ok := c[k]; return v, ok }
func (c MapCache) Put(k, v string)             { c[k] = v }

type Counter map[string]int

func (c Counter) Inc(n string) { c[n]++ }

type Service struct {
	db      map[string]string
	cache   Cache
	metrics Metrics
}

type Option func(*Service)

func WithCache(c Cache) Option     { return func(s *Service) { s.cache = c } }
func WithMetrics(m Metrics) Option { return func(s *Service) { s.metrics = m } }

// New fills every optional field with a null object, so Lookup never checks.
func New(db map[string]string, opts ...Option) *Service {
	s := &Service{db: db, cache: NoCache{}, metrics: NoMetrics{}}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *Service) Lookup(code string) (string, error) {
	if url, ok := s.cache.Get(code); ok {
		s.metrics.Inc("hit")
		return url, nil
	}
	s.metrics.Inc("miss")
	url, ok := s.db[code]
	if !ok {
		// "Not found" is a real outcome: never hide it behind a null object.
		return "", fmt.Errorf("unknown code %q", code)
	}
	s.cache.Put(code, url)
	return url, nil
}
