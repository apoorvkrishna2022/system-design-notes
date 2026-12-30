package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

// TokenBucket is a per-client rate limiter: the bucket refills at rate tokens
// per second up to burst, and each request spends one token.
type TokenBucket struct {
	mu          sync.Mutex
	rate, burst float64
	now         func() time.Time
	buckets     map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewTokenBucket(rate, burst float64, now func() time.Time) *TokenBucket {
	return &TokenBucket{rate: rate, burst: burst, now: now, buckets: map[string]*bucket{}}
}

func (l *TokenBucket) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.burst, last: t}
		l.buckets[key] = b
	}
	b.tokens = min(l.burst, b.tokens+t.Sub(b.last).Seconds()*l.rate)
	b.last = t
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Gateway is the single public entry point. Cross-cutting rules live here once
// instead of being copied into every backend.
type Gateway struct {
	routes  map[string]*httputil.ReverseProxy // path prefix -> backend
	apiKeys map[string]string                 // API key -> user id
	limiter *TokenBucket
}

func NewGateway(backends map[string]string, apiKeys map[string]string, l *TokenBucket) (*Gateway, error) {
	g := &Gateway{routes: map[string]*httputil.ReverseProxy{}, apiKeys: apiKeys, limiter: l}
	for prefix, raw := range backends {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		g.routes[prefix] = &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) { p.SetURL(u) }}
	}
	return g, nil
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, ok := g.apiKeys[r.Header.Get("X-API-Key")]
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !g.limiter.Allow(user) {
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	// Never trust an identity header sent by the client: overwrite it.
	r.Header.Set("X-User-ID", user)
	r.Header.Del("X-API-Key")
	for prefix, proxy := range g.routes {
		if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
			proxy.ServeHTTP(w, r)
			return
		}
	}
	http.NotFound(w, r)
}
