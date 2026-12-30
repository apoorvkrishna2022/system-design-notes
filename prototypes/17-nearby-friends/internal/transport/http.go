// Package transport exposes the service over HTTP, WebSocket and SSE.
package transport

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/pubsub"
	"prototypes/17-nearby-friends/internal/service"
	"prototypes/17-nearby-friends/internal/websocket"
)

//go:embed map.html
var mapPage []byte

type api struct {
	d   *service.Deployment
	bus *pubsub.Discovery // only for stats and failure injection
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func bad(w http.ResponseWriter, msg string) { writeJSON(w, 400, map[string]string{"error": msg}) }

func queryLoc(r *http.Request) (domain.Loc, bool) {
	lat, e1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, e2 := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	l := domain.Loc{Lat: lat, Lon: lon}
	return l, e1 == nil && e2 == nil && l.Valid()
}

func (a *api) connect(r *http.Request) (*service.ConnServer, *service.Session, error) {
	user := r.URL.Query().Get("user")
	loc, ok := queryLoc(r)
	if user == "" || !ok {
		return nil, nil, errors.New("user, lat and lon required")
	}
	s := a.d.Pick(user)
	if s == nil {
		return nil, nil, errors.New("no server available")
	}
	sess, err := s.Connect(user, loc, r.URL.Query().Get("strangers") == "1")
	return s, sess, err
}

// ws: location updates go up and friend events come down one connection.
func (a *api) ws(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Upgrade(w, r)
	if err != nil {
		return
	}
	defer ws.Close()
	s, sess, err := a.connect(r)
	if err != nil {
		return
	}
	done := make(chan struct{})
	go func() { // writer
		defer close(done)
		for {
			ev, ok := sess.Out.Pop()
			if !ok {
				break
			}
			b, _ := json.Marshal(ev)
			if ws.WriteText(b) != nil {
				break
			}
		}
		ws.Close() // unblocks the reader below
	}()
	for {
		msg, err := ws.ReadText()
		if err != nil {
			break
		}
		var l domain.Loc
		if json.Unmarshal(msg, &l) == nil && l.Valid() {
			s.Update(sess.User, l)
		}
	}
	s.Disconnect(sess)
	<-done
}

// sse is the one-way alternative, easy to watch with curl.
func (a *api) sse(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		bad(w, "streaming unsupported")
		return
	}
	s, sess, err := a.connect(r)
	if err != nil {
		bad(w, err.Error())
		return
	}
	defer s.Disconnect(sess)
	go func() { <-r.Context().Done(); s.Disconnect(sess) }()
	w.Header().Set("Content-Type", "text/event-stream")
	f.Flush()
	for {
		ev, ok := sess.Out.Pop()
		if !ok {
			return
		}
		b, _ := json.Marshal(ev)
		fmt.Fprintf(w, "data: %s\n\n", b)
		f.Flush()
	}
}

func (a *api) location(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")
	loc, ok := queryLoc(r)
	s := a.d.Pick(user)
	if !ok || s == nil {
		bad(w, "user, lat, lon required")
		return
	}
	if err := s.Update(user, loc); err != nil {
		bad(w, err.Error()+" (open /sse or /ws first)")
		return
	}
	writeJSON(w, 200, map[string]string{"server": s.Name})
}

func (a *api) addFriend(w http.ResponseWriter, r *http.Request) {
	u := r.URL.Query().Get("user")
	if err := a.d.AddFriend(u, r.URL.Query().Get("friend")); err != nil {
		bad(w, err.Error())
		return
	}
	writeJSON(w, 200, a.d.Friends.Of(u))
}

func (a *api) removeFriend(w http.ResponseWriter, r *http.Request) {
	u := r.URL.Query().Get("user")
	a.d.RemoveFriend(u, r.URL.Query().Get("friend"))
	writeJSON(w, 200, a.d.Friends.Of(u))
}

func (a *api) history(w http.ResponseWriter, r *http.Request) {
	h, err := a.d.History.For(r.URL.Query().Get("user"))
	if err != nil {
		bad(w, err.Error())
		return
	}
	writeJSON(w, 200, h)
}

func (a *api) stats(w http.ResponseWriter, _ *http.Request) {
	a.bus.Heartbeat()
	out := map[string]any{"cachedLocations": a.d.Cache.Len()}
	for _, n := range a.bus.Names() {
		ch, pub, del, lost, up := a.bus.Get(n).Stats()
		out[n] = map[string]any{"up": up, "channels": ch, "published": pub, "delivered": del, "lost": lost}
	}
	for _, s := range a.d.Servers {
		ses, ch, fwd, filt, re := s.Stats()
		out[s.Name] = map[string]any{"sessions": ses, "channels": ch, "forwarded": fwd, "filtered": filt, "resubscribed": re}
	}
	writeJSON(w, 200, out)
}

func (a *api) node(w http.ResponseWriter, r *http.Request) {
	n := a.bus.Get(r.URL.Query().Get("name"))
	if n == nil {
		bad(w, "unknown node")
		return
	}
	up := r.URL.Query().Get("up") == "true"
	n.SetUp(up)
	writeJSON(w, 200, map[string]any{"node": n.Name, "up": up})
}

func (a *api) drain(w http.ResponseWriter, r *http.Request) {
	s := a.d.Server(r.URL.Query().Get("server"))
	if s == nil {
		bad(w, "unknown server")
		return
	}
	writeJSON(w, 200, map[string]int{"reconnecting": s.Drain()})
}

// NewHandler routes the whole API.
func NewHandler(d *service.Deployment, bus *pubsub.Discovery) http.Handler {
	a := &api{d, bus}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", a.ws)
	mux.HandleFunc("GET /sse", a.sse)
	mux.HandleFunc("POST /v1/location", a.location)
	mux.HandleFunc("POST /v1/friends", a.addFriend)
	mux.HandleFunc("DELETE /v1/friends", a.removeFriend)
	mux.HandleFunc("GET /v1/history", a.history)
	mux.HandleFunc("GET /v1/stats", a.stats)
	mux.HandleFunc("POST /admin/node", a.node)
	mux.HandleFunc("POST /admin/drain", a.drain)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(mapPage)
	})
	return mux
}
