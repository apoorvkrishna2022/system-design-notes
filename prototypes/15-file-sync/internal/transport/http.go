// Package transport translates HTTP into service calls; no business logic.
// The X-User header stands in for real authentication. It is NOT secure.
//
//	PUT    /files/{path}?base=N[&owner=]    upload a whole file (server splits)
//	GET    /files/{path}[?version=N&owner=]
//	DELETE /files/{path}?base=N
//	GET    /revisions/{path}
//	POST   /share?path=&with=&write=true
//	GET    /poll?cursor=N&timeout=30s       long poll
package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/domain"
	"prototypes/15-file-sync/internal/service"
)

const maxFile = 16 << 20

func Handler(s *service.Sync, split chunker.Splitter) http.Handler {
	mux := http.NewServeMux()
	handle := func(pattern string, f func(user string, ref domain.Ref, w http.ResponseWriter, r *http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			user := r.Header.Get("X-User")
			if user == "" || user == "." || user == ".." {
				http.Error(w, "X-User header required", http.StatusUnauthorized)
				return
			}
			ref := domain.Ref{Owner: user, Path: r.PathValue("path")}
			if o := r.URL.Query().Get("owner"); o != "" {
				ref.Owner = o
			}
			v, err := f(user, ref, w, r)
			switch {
			case errors.Is(err, domain.ErrForbidden):
				http.Error(w, err.Error(), 403)
			case errors.Is(err, domain.ErrNotFound):
				http.Error(w, err.Error(), 404)
			case errors.Is(err, domain.ErrConflict):
				http.Error(w, err.Error(), 409)
			case err != nil:
				http.Error(w, err.Error(), 400)
			case v != nil:
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(v)
			}
		})
	}
	number := func(r *http.Request, name string) int {
		n, _ := strconv.Atoi(r.URL.Query().Get(name))
		return n
	}

	handle("PUT /files/{path...}", func(user string, ref domain.Ref, w http.ResponseWriter, r *http.Request) (any, error) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFile))
		if err != nil {
			return nil, err
		}
		v, blocks, sent, err := s.PutFile(user, "web", ref, number(r, "base"), data, split)
		return map[string]int{"version": v.Number, "blocks": blocks, "newBlocks": sent}, err
	})
	handle("GET /files/{path...}", func(user string, ref domain.Ref, w http.ResponseWriter, r *http.Request) (any, error) {
		data, v, err := s.ReadFile(user, ref, number(r, "version"))
		if err != nil {
			return nil, err
		}
		w.Header().Set("X-Version", strconv.Itoa(v.Number))
		w.Header().Set("Content-Type", "application/octet-stream") // never render user files
		w.Write(data)
		return nil, nil
	})
	handle("DELETE /files/{path...}", func(user string, ref domain.Ref, _ http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]string{"deleted": ref.Path}, s.Delete(user, "web", ref, number(r, "base"))
	})
	handle("GET /revisions/{path...}", func(user string, ref domain.Ref, _ http.ResponseWriter, _ *http.Request) (any, error) {
		return s.Revisions(user, ref)
	})
	handle("POST /share", func(user string, _ domain.Ref, _ http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		return map[string]string{"shared": q.Get("path")}, s.Share(user, q.Get("path"), q.Get("with"), q.Get("write") == "true")
	})
	handle("GET /poll", func(user string, _ domain.Ref, _ http.ResponseWriter, r *http.Request) (any, error) {
		timeout, err := time.ParseDuration(r.URL.Query().Get("timeout"))
		if err != nil || timeout <= 0 || timeout > time.Minute {
			timeout = 30 * time.Second
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		changes, cursor := s.Poll(ctx, user, number(r, "cursor"))
		return map[string]any{"changes": changes, "cursor": cursor}, nil
	})
	return mux
}
