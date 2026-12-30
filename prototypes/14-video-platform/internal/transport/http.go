// Package transport translates HTTP into service calls; no business logic.
//
//	POST /api/videos {"title":..,"size":..}  -> id + pre-signed upload URL
//	PUT  <uploadUrl>&chunk=N                 -> store one chunk
//	GET  /api/videos/{id}/upload             -> missing chunks (resume)
//	POST /api/videos/{id}/complete           -> "upload finished", transcode
//	GET  /api/videos/{id}                    -> status
//	GET  /videos/{id}/master.m3u8            -> playback (the "CDN")
package transport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"strconv"

	"prototypes/14-video-platform/internal/domain"
	"prototypes/14-video-platform/internal/service"
)

func Handler(p *service.Platform) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/videos", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Title string `json:"title"`
			Size  int    `json:"size"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, "bad JSON", 400)
			return
		}
		t, err := p.Create(req.Title, req.Size)
		reply(w, t, err)
	})
	mux.HandleFunc("PUT /upload/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := p.Signer.Verify("PUT", r.URL.Path, r.URL.Query()); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		n, err := strconv.Atoi(r.URL.Query().Get("chunk"))
		if err != nil {
			http.Error(w, "chunk number required", 400)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(p.ChunkSize)))
		if err != nil {
			http.Error(w, "chunk too large", http.StatusRequestEntityTooLarge)
			return
		}
		err = p.Uploads.PutChunk(r.PathValue("id"), n, data, r.Header.Get("X-Chunk-SHA256"))
		reply(w, map[string]int{"stored": n}, err)
	})
	mux.HandleFunc("GET /api/videos/{id}/upload", func(w http.ResponseWriter, r *http.Request) {
		s, err := p.Uploads.Status(r.PathValue("id"))
		reply(w, map[string]any{"missing": s.Missing()}, err)
	})
	mux.HandleFunc("POST /api/videos/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		rep, err := p.Process(r.PathValue("id"))
		reply(w, map[string]any{"tasks": rep.Done, "retries": rep.Retries}, err)
	})
	mux.HandleFunc("GET /api/videos/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := p.Video(r.PathValue("id"))
		reply(w, v, err)
	})
	mux.HandleFunc("GET /videos/{key...}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		data, err := p.Playback(key)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		switch path.Ext(key) {
		case ".m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		case ".ts": // segments never change, so any cache may keep them long
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		w.Write(data)
	})
	return mux
}

func reply(w http.ResponseWriter, v any, err error) {
	if err != nil {
		code := 500
		switch {
		case errors.Is(err, domain.ErrNoSession), errors.Is(err, domain.ErrNoVideo):
			code = 404
		case errors.Is(err, domain.ErrState):
			code = 409
		case errors.Is(err, domain.ErrChunk):
			code = 400
		case errors.Is(err, domain.ErrMalformed):
			code = 422
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
