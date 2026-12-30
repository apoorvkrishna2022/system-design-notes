// Package transport maps HTTP to the services. No ranking logic lives here.
package transport

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
)

//go:embed web/index.html
var page []byte

// Deps are the operations the HTTP API exposes.
type Deps struct {
	Suggest func(prefix string) ([]domain.Suggestion, error)
	Record  func(query string, at time.Time) error
	Rebuild func() (queries int, err error)
	Block   func(term string)
}

func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, status int, err error) {
		reply(w, status, map[string]string{"error": err.Error()})
	}
	body := func(w http.ResponseWriter, r *http.Request) (req struct{ Query, Term string }, ok bool) {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			fail(w, http.StatusBadRequest, errors.New("invalid JSON"))
			return req, false
		}
		return req, true
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /api/suggest", func(w http.ResponseWriter, r *http.Request) {
		list, err := d.Suggest(r.URL.Query().Get("q"))
		if err != nil {
			fail(w, http.StatusServiceUnavailable, err)
			return
		}
		// Let the browser reuse the answer for a while. "private" keeps shared
		// caches from mixing users once results become personal.
		w.Header().Set("Cache-Control", "private, max-age=60")
		reply(w, http.StatusOK, map[string]any{"suggestions": list})
	})
	mux.HandleFunc("POST /api/search", func(w http.ResponseWriter, r *http.Request) {
		if req, ok := body(w, r); ok {
			if err := d.Record(req.Query, time.Now()); err != nil {
				fail(w, http.StatusInternalServerError, err)
				return
			}
			w.WriteHeader(http.StatusAccepted)
		}
	})
	// The two admin endpoints are unauthenticated: this binds to localhost.
	mux.HandleFunc("POST /api/rebuild", func(w http.ResponseWriter, r *http.Request) {
		n, err := d.Rebuild()
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		reply(w, http.StatusOK, map[string]int{"queries": n})
	})
	mux.HandleFunc("POST /api/block", func(w http.ResponseWriter, r *http.Request) {
		if req, ok := body(w, r); ok {
			d.Block(req.Term)
			w.WriteHeader(http.StatusNoContent)
		}
	})
	return mux
}
