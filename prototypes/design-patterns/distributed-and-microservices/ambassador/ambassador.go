package main

import (
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

// Ambassador is a local proxy for OUTBOUND calls. The app calls localhost with
// a naive client; retries, timeouts and circuit breaking happen here.
type Ambassador struct {
	Upstream  string // the app never needs to know this
	Retries   int
	Backoff   time.Duration // doubles after each failure
	Timeout   time.Duration // per attempt
	Threshold int           // consecutive failed requests that open the circuit
	Cooldown  time.Duration
	Now       func() time.Time

	mu        sync.Mutex
	failures  int
	openUntil time.Time
}

func (a *Ambassador) open() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Now().Before(a.openUntil)
}

func (a *Ambassador) record(ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ok {
		a.failures = 0
		return
	}
	a.failures++
	if a.failures >= a.Threshold {
		a.openUntil = a.Now().Add(a.Cooldown)
	}
}

// ServeHTTP handles GET only: retrying a non-idempotent request could repeat
// its effect.
func (a *Ambassador) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is retried", http.StatusMethodNotAllowed)
		return
	}
	if a.open() {
		http.Error(w, "circuit open", http.StatusServiceUnavailable)
		return
	}
	wait := a.Backoff
	for attempt := 0; attempt <= a.Retries; attempt++ {
		if attempt > 0 {
			time.Sleep(wait)
			wait *= 2
		}
		code, body, err := a.try(r.Context(), r.URL.RequestURI())
		if err == nil && code < 500 {
			a.record(true)
			w.WriteHeader(code)
			w.Write(body)
			return
		}
		if r.Context().Err() != nil {
			return // the caller left: not evidence against the provider
		}
	}
	a.record(false)
	http.Error(w, "upstream failed", http.StatusBadGateway)
}

func (a *Ambassador) try(ctx context.Context, uri string) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, a.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.Upstream+uri, nil)
	if err != nil {
		return 0, nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return res.StatusCode, body, err
}
