// Package transport is the HTTP face of the gateway: it extracts who is
// calling, asks the service, and turns the answer into status and headers.
package transport

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/service"
)

// Gateway is rate limiting middleware in front of a backend.
type Gateway struct {
	Service *service.Limiter
	Next    http.Handler
}

// identity: a real gateway authenticates the API key first, otherwise a client
// can invent a new key per request. X-Forwarded-For is deliberately ignored
// because the client can forge it.
func identity(r *http.Request) service.Identity {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return service.Identity{APIKey: r.Header.Get("X-API-Key"), IP: host}
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := identity(r)
	release, err := g.Service.Admit(r.URL.Path, id)
	if errors.Is(err, domain.ErrTooConcurrent) {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer release()

	res, err := g.Service.Check(r.URL.Path, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	if d := res.Decision; d != nil {
		h := w.Header()
		h.Set("X-RateLimit-Rule", res.Rule)
		h.Set("X-RateLimit-Limit", strconv.Itoa(d.Limit))
		h.Set("X-RateLimit-Remaining", strconv.Itoa(d.Remaining))
		h.Set("X-RateLimit-Reset", ceilSeconds(d.Reset)) // seconds from now
		if !d.Allowed {
			h.Set("Retry-After", ceilSeconds(d.RetryAfter))
			http.Error(w, "too many requests: rule "+res.Rule+", retry in "+ceilSeconds(d.RetryAfter)+"s",
				http.StatusTooManyRequests)
			return
		}
	}
	if res.Delay > 0 { // leaky bucket: hold the request until its turn
		select {
		case <-time.After(res.Delay):
		case <-r.Context().Done():
			return
		}
	}
	g.Next.ServeHTTP(w, r)
}

func ceilSeconds(d time.Duration) string { return strconv.Itoa(int(math.Ceil(d.Seconds()))) }

// NewMux adds the admin endpoints. They bypass the limiter, and in production
// would need authentication and a separate port.
func NewMux(g *Gateway) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", g)
	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, _ *http.Request) {
		s := &g.Service.Stats
		fmt.Fprintf(w, "allowed %d\nlimited %d\nshadowed %d\nlocal_rejects %d\nshed %d\ntoo_concurrent %d\nfailed_open %d\nfailed_closed %d\n",
			s.Allowed.Load(), s.Limited.Load(), s.Shadowed.Load(), s.LocalRejects.Load(), s.Shed.Load(),
			s.TooConcurrent.Load(), s.FailedOpen.Load(), s.FailedClosed.Load())
	})
	mux.HandleFunc("PUT /admin/rules", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		n := 0
		if err == nil {
			n, err = g.Service.Rules.Save(body)
		}
		if err != nil {
			http.Error(w, "rules rejected: "+err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "loaded %d rules\n", n)
	})
	return mux
}

// Backend stands for the protected service. ?work=50ms makes it slow.
func Backend(w http.ResponseWriter, r *http.Request) {
	if d, err := time.ParseDuration(r.URL.Query().Get("work")); err == nil {
		time.Sleep(min(d, 5*time.Second))
	}
	fmt.Fprintln(w, "ok", r.URL.Path)
}
