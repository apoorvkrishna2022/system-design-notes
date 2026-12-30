// Package transport maps the chapter's API to the service.
package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/service"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := 500
	switch {
	case errors.Is(err, domain.ErrBadRequest):
		code = 400
	case errors.Is(err, domain.ErrBadSignature):
		code = 401
	case errors.Is(err, domain.ErrNotFound):
		code = 404
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

// NewHandler serves the API for the given current month.
func NewHandler(s *service.Leaderboards, currentMonth func() string) http.Handler {
	mux := http.NewServeMux()
	month := func(r *http.Request) string {
		if m := r.URL.Query().Get("month"); m != "" {
			return m
		}
		return currentMonth()
	}
	mux.HandleFunc("POST /v1/scores", func(w http.ResponseWriter, r *http.Request) {
		var win domain.Win
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&win); err != nil {
			fail(w, domain.ErrBadRequest)
			return
		}
		if win.Month == "" {
			win.Month = currentMonth()
		}
		score, dup, err := s.Submit(win, r.Header.Get("X-Signature"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"user_id": win.User, "score": score, "duplicate": dup})
	})
	mux.HandleFunc("GET /v1/scores", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil {
			n = 10
		}
		m := month(r)
		writeJSON(w, 200, map[string]any{"month": m, "data": s.Top(m, min(max(n, 1), 100))})
	})
	mux.HandleFunc("GET /v1/scores/{user}", func(w http.ResponseWriter, r *http.Request) {
		e, err := s.Player(month(r), r.PathValue("user"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"user_info": e})
	})
	mux.HandleFunc("GET /v1/scores/{user}/around", func(w http.ResponseWriter, r *http.Request) {
		es, err := s.Around(month(r), r.PathValue("user"), 4)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"data": es})
	})
	mux.HandleFunc("GET /v1/percentiles", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.Percentiles(month(r), []int{50, 90, 99}))
	})
	return mux
}
