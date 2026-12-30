// Package transport is the HTTP API of the feed. No business logic here.
package transport

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/service"
)

// Tokens issues "auth_token" values: the user id plus an HMAC of it, so any web
// server can verify one without a session lookup (the web tier stays
// stateless). Real tokens also expire.
type Tokens struct{ Key []byte }

func (t Tokens) Issue(u domain.UserID) string {
	m := hmac.New(sha256.New, t.Key)
	m.Write([]byte(u))
	return string(u) + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Verify returns the user a token belongs to.
func (t Tokens) Verify(token string) (domain.UserID, bool) {
	u, _, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(t.Issue(domain.UserID(u))), []byte(token)) {
		return "", false
	}
	return domain.UserID(u), true
}

// Handler serves the API. GET /v1/login hands out a token with no password; it
// exists only so that you can try the prototype.
func Handler(feed *service.Feed, tokens Tokens) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, msg string) { reply(w, code, map[string]string{"error": msg}) }
	authed := func(h func(http.ResponseWriter, *http.Request, domain.UserID)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			u, ok := tokens.Verify(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if !ok {
				fail(w, 401, "missing or invalid auth token")
				return
			}
			h(w, r, u)
		}
	}
	mux.HandleFunc("GET /v1/login", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"auth_token": tokens.Issue(domain.UserID(r.URL.Query().Get("user")))})
	})
	mux.HandleFunc("POST /v1/me/feed", authed(func(w http.ResponseWriter, r *http.Request, u domain.UserID) {
		p, err := feed.Publish(u, r.FormValue("content"))
		switch {
		case errors.Is(err, domain.ErrRateLimited):
			fail(w, 429, err.Error())
		case err != nil:
			fail(w, 400, err.Error())
		default:
			reply(w, 201, p)
		}
	}))
	mux.HandleFunc("GET /v1/me/feed", authed(func(w http.ResponseWriter, r *http.Request, u domain.UserID) {
		cursor, _ := strconv.ParseUint(r.URL.Query().Get("cursor"), 10, 64)
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			limit = 10
		}
		reply(w, 200, feed.Read(u, domain.PostID(cursor), limit))
	}))
	mux.HandleFunc("POST /v1/posts/{id}/like", authed(func(w http.ResponseWriter, r *http.Request, u domain.UserID) {
		id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
		n, err := feed.Like(u, domain.PostID(id))
		if err != nil {
			fail(w, 404, err.Error())
			return
		}
		reply(w, 200, map[string]int{"likes": n})
	}))
	mux.HandleFunc("POST /v1/me/follow", authed(func(w http.ResponseWriter, r *http.Request, u domain.UserID) {
		if r.FormValue("user") == "" {
			fail(w, 400, "need user")
			return
		}
		feed.Follow(u, domain.UserID(r.FormValue("user")))
		reply(w, 200, map[string]string{"following": r.FormValue("user")})
	}))
	return mux
}
