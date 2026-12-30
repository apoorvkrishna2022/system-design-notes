package transport

import (
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"prototypes/12-chat-system/internal/discovery"
	"prototypes/12-chat-system/internal/service"
)

//go:embed page.html
var page []byte

// Tokens issues signed user tokens that any server can check without a lookup.
type Tokens struct{ Key []byte }

// Issue returns a token for user.
func (t Tokens) Issue(user string) string {
	m := hmac.New(sha256.New, t.Key)
	m.Write([]byte(user))
	return user + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Verify returns the user a token belongs to.
func (t Tokens) Verify(token string) (string, bool) {
	user, _, ok := strings.Cut(token, ".")
	if !ok || user == "" || !hmac.Equal([]byte(t.Issue(user)), []byte(token)) {
		return "", false
	}
	return user, true
}

// API is the stateless server: login, service discovery and history. /login
// asks for no password; it exists only so the prototype can be tried.
func API(chat *service.Chat, registry *discovery.Registry, tokens Tokens, kill func(id string) bool) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, msg string) { reply(w, code, map[string]string{"error": msg}) }
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")
		if user == "" || strings.Contains(user, ".") {
			fail(w, 400, "need a user name without dots")
			return
		}
		s, err := registry.Pick(r.URL.Query().Get("region"))
		if err != nil {
			fail(w, 503, err.Error())
			return
		}
		reply(w, 200, map[string]string{"token": tokens.Issue(user), "server": s.ID, "ws": "ws://" + s.Addr + "/ws"})
	})
	mux.HandleFunc("GET /history", func(w http.ResponseWriter, r *http.Request) {
		user, ok := tokens.Verify(r.URL.Query().Get("token"))
		if !ok {
			fail(w, 401, "bad token")
			return
		}
		room, _ := chat.Social.Room(r.URL.Query().Get("channel"))
		for _, m := range room.Members {
			if m == user {
				before, _ := strconv.ParseUint(r.URL.Query().Get("before"), 10, 64)
				reply(w, 200, chat.Messages.History(room.ID, before, 20))
				return
			}
		}
		fail(w, 403, "not a member")
	})
	mux.HandleFunc("GET /servers", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, registry.Alive()) })
	mux.HandleFunc("POST /servers/{id}/kill", func(w http.ResponseWriter, r *http.Request) {
		// A browser on another site must not be able to trigger this.
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
			fail(w, 403, "cross-origin request refused")
			return
		}
		if !kill(r.PathValue("id")) {
			fail(w, 404, "unknown server")
			return
		}
		reply(w, 200, map[string]string{"killed": r.PathValue("id")})
	})
	return mux
}
