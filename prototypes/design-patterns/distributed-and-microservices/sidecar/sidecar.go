package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

// Sidecar sits beside ONE service instance and handles inbound concerns. It
// speaks only HTTP to the app, so the app can be in any language and unchanged.
type Sidecar struct {
	Token string
	proxy *httputil.ReverseProxy

	mu   sync.Mutex
	hits map[int]int // status code -> count
	Log  []string
}

func NewSidecar(appURL, token string) (*Sidecar, error) {
	u, err := url.Parse(appURL)
	if err != nil {
		return nil, err
	}
	return &Sidecar{Token: token, hits: map[int]int{},
		proxy: &httputil.ReverseProxy{Rewrite: func(p *httputil.ProxyRequest) { p.SetURL(u) }}}, nil
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(c int) { r.code = c; r.ResponseWriter.WriteHeader(c) }

func (s *Sidecar) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
	if r.Header.Get("Authorization") != "Bearer "+s.Token {
		http.Error(rec, "unauthorized", http.StatusUnauthorized)
	} else {
		s.proxy.ServeHTTP(rec, r)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits[rec.code]++
	s.Log = append(s.Log, fmt.Sprintf("%s %s %d", r.Method, r.URL.Path, rec.code))
}

func (s *Sidecar) Metrics() map[int]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int]int{}
	for k, v := range s.hits {
		out[k] = v
	}
	return out
}
