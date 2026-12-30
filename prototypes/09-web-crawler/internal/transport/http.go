// Package transport maps HTTP to the crawler: start crawls, inspect results,
// and browse the fake web under /site/<host>/<path>.
package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"prototypes/09-web-crawler/internal/app"
	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/fakeweb"
)

// NewHandler serves crawls that store pages under dir.
func NewHandler(dir string) http.Handler {
	var mu sync.Mutex // one crawl at a time
	var last *app.App
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		e.Encode(v)
	}
	mux.HandleFunc("POST /crawl", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		o := app.Defaults()
		o.ContentDir = dir
		o.Naive = r.URL.Query().Get("frontier") == "fifo"
		if o.Naive {
			o.Config.MaxPages = 300
		}
		if r.URL.Query().Get("traps") == "off" {
			o.Config.Limits.MaxDepth, o.Config.Limits.HostBudget, o.Config.Limits.MaxRepeats, o.Config.Limits.MaxURLLength = 0, 0, 0, 0
			o.Config.MaxPages = 600
		}
		last = app.Build(o)
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		last.Crawler.Run(ctx)
		stats, _ := last.Crawler.Results()
		conc, gap, forbidden := last.Web.Load()
		writeJSON(w, struct {
			Stats         domain.Stats `json:"stats"`
			DNSLookups    int          `json:"dns_lookups"`
			MaxConcurrent int          `json:"max_concurrent_per_host"`
			MinGap        string       `json:"min_gap_per_host"`
			Forbidden     int          `json:"forbidden_requests"`
		}{stats, last.DNS.Lookups(), conc, gap.String(), forbidden})
	})
	mux.HandleFunc("GET /pages", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if last == nil {
			http.Error(w, "run POST /crawl first", http.StatusConflict)
			return
		}
		urls, _ := last.Content.Stored()
		writeJSON(w, map[string]any{"stored": urls, "copyright_hits": last.Monitor.Hits()})
	})
	web, _ := fakeweb.New(0)
	mux.HandleFunc("GET /site/", func(w http.ResponseWriter, r *http.Request) {
		res := web.Lookup(strings.TrimPrefix(r.URL.RequestURI(), "/site/"))
		// Served as plain text so you see the markup the crawler sees.
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if res.Location != "" {
			w.Header().Set("Location", res.Location)
		}
		w.WriteHeader(res.Status)
		w.Write(res.Body)
	})
	return mux
}
