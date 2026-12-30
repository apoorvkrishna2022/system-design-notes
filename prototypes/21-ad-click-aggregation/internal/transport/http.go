// Package transport is the HTTP API of the chapter. No business logic here.
package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/service"
	"prototypes/21-ad-click-aggregation/internal/window"
)

// API serves queries and accepts clicks.
type API struct {
	Query  service.Query
	Ingest func(domain.Click) error
}

// param reads a positive integer query parameter.
func param(r *http.Request, name string, def, limit int) int {
	if v, err := strconv.Atoi(r.URL.Query().Get(name)); err == nil && v > 0 {
		return min(v, limit)
	}
	return def
}

func filter(r *http.Request) string {
	if f := r.URL.Query().Get("filter"); f != "" {
		return f
	}
	return "all"
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/clicks", func(w http.ResponseWriter, r *http.Request) {
		var c domain.Click
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil || c.ID == "" || c.AdID == "" {
			reply(w, http.StatusBadRequest, map[string]string{"error": "need JSON with ID and AdID"})
			return
		}
		c.IngestTime = time.Now().UnixMilli()
		if c.EventTime == 0 {
			c.EventTime = c.IngestTime
		}
		if err := a.Ingest(c); err != nil {
			reply(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		reply(w, http.StatusAccepted, c)
	})
	// last=M means the last M one-minute windows, including the current one.
	mux.HandleFunc("GET /v1/ads/{ad}/aggregated_count", func(w http.ResponseWriter, r *http.Request) {
		to := time.Now().UnixMilli()
		from := window.Tumbling(to, domain.Minute) - int64(param(r, "last", 1, 1440)-1)*domain.Minute
		reply(w, http.StatusOK, domain.AdCount{AdID: r.PathValue("ad"),
			Count: a.Query.Count(r.PathValue("ad"), filter(r), from, to)})
	})
	mux.HandleFunc("GET /v1/ads/popular_ads", func(w http.ResponseWriter, r *http.Request) {
		end := time.Now().UnixMilli() + domain.Minute
		reply(w, http.StatusOK, a.Query.TopAds(param(r, "count", 10, 100), param(r, "window", 1, 1440), filter(r), end))
	})
	return mux
}
