// Package service is the business logic: the shorten and redirect flows. It
// depends on repository interfaces only, never on a concrete store.
package service

// The URL shortening and redirecting flows from chapter 8. The service holds no
// data of its own apart from its cache and ID block, so more copies can be
// added behind a load balancer.

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"prototypes/08-url-shortener/internal/base62"
	"prototypes/08-url-shortener/internal/bloom"
	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/repository"
	"prototypes/08-url-shortener/internal/singleflight"
)

// Cache is what the service needs from a cache.
type Cache interface {
	Get(key string) (string, bool)
	Put(key, val string, ttl time.Duration)
}

// Service is built from interfaces and small mechanisms, all injected.
type Service struct {
	links  repository.LinkRepository
	urls   repository.URLIndex
	cache  Cache
	flight singleflight.Group
	ids    *IDGen
	bloom  *bloom.Filter // codes in use; rejects unknown codes from memory
	now    func() time.Time
}

func New(links repository.LinkRepository, urls repository.URLIndex, cache Cache, ids *IDGen, filter *bloom.Filter, now func() time.Time) *Service {
	for _, code := range links.Codes() { // a bloom filter lives in memory: rebuild it
		filter.Add(code)
	}
	return &Service{links: links, urls: urls, cache: cache, ids: ids, bloom: filter, now: now}
}

// encode turns a link into its cached form.
func encode(l domain.Link) string {
	b, _ := json.Marshal(l) // cannot fail for these field types
	return string(b)
}

const (
	cacheTTL    = 10 * time.Minute
	negativeTTL = 5 * time.Second // remember "no such code" briefly
	missing     = ""              // cached marker for a code that does not exist
)

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	// The scheme check matters: redirecting to javascript: or data: URLs would
	// let the shortener deliver attacks under its own name.
	return err == nil && len(raw) <= 2048 && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func validAlias(a string) bool {
	if len(a) < 3 || len(a) > 32 || a == "api" {
		return false
	}
	return strings.Trim(a, base62.Alphabet) == ""
}

// Shorten follows the chapter's flow: look the URL up, otherwise take a new ID,
// base62 it and store both directions. Links with an alias or TTL are personal,
// so they are not shared through the URL index.
func (s *Service) Shorten(longURL, alias string, ttl time.Duration) (domain.Link, error) {
	if !validURL(longURL) {
		return domain.Link{}, domain.ErrBadURL
	}
	link := domain.Link{LongURL: longURL}
	if ttl > 0 {
		link.Expires = s.now().Add(ttl)
	}
	shared := alias == "" && ttl == 0
	if shared {
		if code, err := s.urls.Lookup(longURL); err == nil {
			return domain.Link{Code: code, LongURL: longURL}, nil
		}
	}
	if alias != "" {
		if !validAlias(alias) {
			return domain.Link{}, domain.ErrBadAlias
		}
		link.Code = alias
		ok, err := s.insert(link)
		if err != nil {
			return domain.Link{}, err
		}
		if !ok {
			return domain.Link{}, domain.ErrTaken
		}
		return link, nil
	}
	for {
		id, err := s.ids.Next()
		if err != nil {
			return domain.Link{}, err
		}
		link.Code = base62.Encode(base62.Scramble(id))
		ok, err := s.insert(link)
		if err != nil {
			return domain.Link{}, err
		}
		if ok { // false only if a custom alias already took this code
			break
		}
	}
	if shared {
		// Two requests can both miss the lookup above. The unique constraint
		// picks one winner and the loser returns the winner's code. The
		// loser's code row is left orphaned, which is harmless.
		winner, err := s.urls.Claim(longURL, link.Code)
		if err != nil {
			return domain.Link{}, err
		}
		link.Code = winner
	}
	return link, nil
}

func (s *Service) insert(l domain.Link) (bool, error) {
	ok, err := s.links.Insert(l)
	if ok {
		s.bloom.Add(l.Code)
		s.cache.Put(l.Code, encode(l), cacheTTL) // also evicts a cached "missing"
	}
	return ok, err
}

// Resolve is the hot path: bloom filter, then cache, then database.
func (s *Service) Resolve(code string) (domain.Link, error) {
	// The bloom filter is local to this process. With several web servers it
	// would have to be shared, or new links would 404 on the other servers.
	if !s.bloom.MayContain(code) {
		return domain.Link{}, domain.ErrNotFound
	}
	val, ok := s.cache.Get(code)
	if !ok {
		var err error
		val, err = s.flight.Do(code, func() (string, error) {
			l, err := s.links.Find(code)
			if errors.Is(err, domain.ErrNotFound) {
				s.cache.Put(code, missing, negativeTTL)
				return missing, nil
			}
			if err != nil {
				return "", err
			}
			v := encode(l)
			s.cache.Put(code, v, cacheTTL)
			return v, nil
		})
		if err != nil {
			return domain.Link{}, err
		}
	}
	if val == missing {
		return domain.Link{}, domain.ErrNotFound
	}
	var l domain.Link
	if err := json.Unmarshal([]byte(val), &l); err != nil {
		return domain.Link{}, err
	}
	if !l.Expires.IsZero() && s.now().After(l.Expires) {
		return domain.Link{}, domain.ErrExpired
	}
	return l, nil
}
