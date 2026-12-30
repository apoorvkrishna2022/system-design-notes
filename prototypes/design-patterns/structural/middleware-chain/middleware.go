package main

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"
)

// Middleware wraps a handler and returns a handler.
type Middleware func(http.Handler) http.Handler

// Chain applies middlewares so the FIRST listed sees the request first.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, m := range slices.Backward(mws) {
		h = m(h)
	}
	return h
}

// statusWriter remembers the status for logging. Note that wrapping hides
// optional interfaces such as http.Flusher from handlers further in.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Logging writes one line per request, including rejected ones.
func Logging(logf func(string)) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sw := &statusWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			logf(fmt.Sprintf("%s %s -> %d", r.Method, r.URL.Path, sw.status))
		})
	}
}

// Recover turns a panic into a 500. It cannot help if the response has already
// started.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type userKey struct{}

// Auth short-circuits: without a known token the handler is never called.
func Auth(tokens map[string]string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := tokens[r.Header.Get("Authorization")]
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
		})
	}
}

// RateLimit is a hand-written token bucket per user, so it must sit after Auth.
// Tokens refill continuously at rate per second up to burst.
func RateLimit(rate, burst float64, now func() time.Time) Middleware {
	type bucket struct {
		tokens float64
		last   time.Time
	}
	var mu sync.Mutex
	buckets := map[string]*bucket{}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, _ := r.Context().Value(userKey{}).(string)
			mu.Lock()
			t := now()
			b := buckets[user]
			if b == nil {
				b = &bucket{burst, t}
				buckets[user] = b
			}
			b.tokens = min(burst, b.tokens+t.Sub(b.last).Seconds()*rate)
			b.last = t
			ok := b.tokens >= 1
			if ok {
				b.tokens--
			}
			mu.Unlock()
			if !ok {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "slow down", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
