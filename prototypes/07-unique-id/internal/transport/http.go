// Package transport exposes the generators over HTTP.
package transport

import (
	"encoding/json"
	"net/http"
	"strconv"

	"prototypes/07-unique-id/internal/base62"
	"prototypes/07-unique-id/internal/domain"
	"prototypes/07-unique-id/internal/service"
	"prototypes/07-unique-id/internal/uuid"
)

// Deps are the services the API needs. Skew injects a clock jump.
type Deps struct {
	Generator *service.Generator
	Tickets   *service.TicketServer
	UUIDv7    *uuid.V7
	Skew      func(ms int64)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

// NewHandler builds the routes.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /id", func(w http.ResponseWriter, r *http.Request) {
		n := 1
		if s := r.URL.Query().Get("n"); s != "" {
			var err error
			if n, err = strconv.Atoi(s); err != nil || n < 1 || n > 1000 {
				fail(w, http.StatusBadRequest, "n must be 1-1000")
				return
			}
		}
		var out []map[string]string
		for range n {
			id, err := d.Generator.Next()
			if err != nil {
				fail(w, http.StatusServiceUnavailable, err.Error())
				return
			}
			// Sent as a string: JavaScript numbers lose precision above 2^53.
			out = append(out, map[string]string{"id": strconv.FormatInt(id, 10), "base62": base62.Encode(id)})
		}
		reply(w, http.StatusOK, out)
	})
	mux.HandleFunc("GET /decode/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 0 {
			fail(w, http.StatusBadRequest, "not a valid id")
			return
		}
		reply(w, http.StatusOK, domain.Decode(id))
	})
	mux.HandleFunc("GET /uuid", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"v4": uuid.NewV4().String(), "v7": d.UUIDv7.Next().String()})
	})
	mux.HandleFunc("GET /ticket", func(w http.ResponseWriter, _ *http.Request) {
		id, err := d.Tickets.Reserve(1)
		if err != nil {
			fail(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		reply(w, http.StatusOK, map[string]int64{"ticket": id})
	})
	mux.HandleFunc("POST /clock", func(w http.ResponseWriter, r *http.Request) {
		ms, err := strconv.ParseInt(r.URL.Query().Get("skew"), 10, 64)
		if err != nil {
			fail(w, http.StatusBadRequest, "need ?skew=<milliseconds>")
			return
		}
		d.Skew(ms)
		reply(w, http.StatusOK, map[string]int64{"skewed_ms": ms})
	})
	return mux
}
