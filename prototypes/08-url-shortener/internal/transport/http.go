// Package transport maps HTTP to the service. No business rules live here.
package transport

import (
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/http"
	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/ratelimit"
	"prototypes/08-url-shortener/internal/service"
	"strconv"
	"time"
)

type shortenRequest struct {
	LongURL    string `json:"longUrl"`
	Alias      string `json:"alias"`
	TTLSeconds int    `json:"ttlSeconds"`
}

// NewHandler wires the HTTP API. redirectStatus is 301 or 302.
func NewHandler(s *service.Service, stats *service.Analytics, limiter *ratelimit.Limiter, redirectStatus int) http.Handler {
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, err error) {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, domain.ErrBadURL), errors.Is(err, domain.ErrBadAlias):
			status = http.StatusBadRequest
		case errors.Is(err, domain.ErrTaken):
			status = http.StatusConflict
		case errors.Is(err, domain.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, domain.ErrExpired):
			status = http.StatusGone
		case errors.Is(err, domain.ErrUnavailable):
			status = http.StatusServiceUnavailable
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
	}

	mux.HandleFunc("POST /api/v1/data/shorten", func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if ok, wait := limiter.Allow(ip); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			return
		}
		var req shortenRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		link, err := s.Shorten(req.LongURL, req.Alias, time.Duration(req.TTLSeconds)*time.Second)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"code": link.Code, "shortUrl": "http://" + r.Host + "/" + link.Code})
	})

	redirect := func(w http.ResponseWriter, r *http.Request) {
		link, err := s.Resolve(r.PathValue("code"))
		if err != nil {
			fail(w, err)
			return
		}
		stats.Record(domain.Click{Code: link.Code, Referrer: r.Referer(), IP: clientIP(r), At: time.Now()})
		status := redirectStatus
		if !link.Expires.IsZero() {
			status = http.StatusFound // never let a browser cache an expiring link
		}
		http.Redirect(w, r, link.LongURL, status)
	}
	mux.HandleFunc("GET /{code}", redirect)
	mux.HandleFunc("GET /api/v1/{code}", redirect)
	mux.HandleFunc("GET /api/v1/stats/{code}", func(w http.ResponseWriter, r *http.Request) {
		st, dropped := stats.Stats(r.PathValue("code"))
		writeJSON(w, http.StatusOK, map[string]any{"stats": st, "events_dropped_total": dropped})
	})
	return mux
}

// clientIP uses the TCP peer. X-Forwarded-For is deliberately ignored: without
// a trusted proxy in front, a client could forge it to dodge the rate limit.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
