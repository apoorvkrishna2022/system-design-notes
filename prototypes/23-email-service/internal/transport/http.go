// Package transport is the webmail REST API plus the real-time channel. It only
// translates between HTTP and the service. Auth is out of scope: callers just say
// ?user=, which a real service must never trust.
package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/pubsub"
	"prototypes/23-email-service/internal/service"
	"prototypes/23-email-service/internal/websocket"
)

// Tenant is one mail domain served by this process.
type Tenant struct {
	Mail *service.Mail
	Hub  *pubsub.Hub
}

const page = `<!doctype html><meta charset=utf-8><title>Toy webmail</title>
<h3>Inbox of <input id=u value="bob@beta.test"> <button onclick=start()>connect</button></h3><ul id=l></ul>
<script>
let ws
function start(){
  if(ws) ws.close()
  l.textContent=''
  ws=new WebSocket('ws://'+location.host+'/v1/ws?user='+encodeURIComponent(u.value))
  ws.onmessage=m=>{const e=JSON.parse(m.data),li=document.createElement('li')
    li.textContent=e.folder+': '+e.from+' - '+e.subject; l.prepend(li)}
}
start()
</script>`

func NewHandler(tenants map[string]Tenant) http.Handler {
	mux := http.NewServeMux()
	find := func(user string) (Tenant, bool) {
		t, ok := tenants[domain.DomainOf(user)]
		return t, ok && t.Mail.HasUser(user)
	}
	// handle routes a request to the mailbox's home domain.
	handle := func(pattern string, fn func(r *http.Request, t Tenant, user string) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			user := r.URL.Query().Get("user")
			t, ok := find(user)
			if !ok {
				respond(w, nil, fmt.Errorf("%w: unknown ?user=", domain.ErrNotFound))
				return
			}
			v, err := fn(r, t, user)
			respond(w, v, err)
		})
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	mux.HandleFunc("POST /v1/messages", func(w http.ResponseWriter, r *http.Request) {
		var dr domain.Draft
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&dr); err != nil {
			respond(w, nil, fmt.Errorf("%w: %v", domain.ErrRejected, err))
			return
		}
		t, ok := find(dr.From)
		if !ok {
			respond(w, nil, fmt.Errorf("%w: unknown sender", domain.ErrRejected))
			return
		}
		e, err := t.Mail.Send(dr)
		respond(w, e, err)
	})
	handle("GET /v1/folders", func(_ *http.Request, t Tenant, user string) (any, error) {
		return t.Mail.Folders(user)
	})
	handle("GET /v1/folders/{folder}/messages", func(r *http.Request, t Tenant, user string) (any, error) {
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		return t.Mail.Page(user, r.PathValue("folder"), q.Get("filter"), q.Get("before"), limit)
	})
	handle("GET /v1/messages/{id}", func(r *http.Request, t Tenant, user string) (any, error) {
		return t.Mail.Get(user, r.PathValue("id"))
	})
	handle("PATCH /v1/messages/{id}", func(r *http.Request, t Tenant, user string) (any, error) {
		var body struct {
			Read   *bool  `json:"is_read"`
			Folder string `json:"folder"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4096)).Decode(&body); err != nil {
			return nil, fmt.Errorf("%w: %v", domain.ErrRejected, err)
		}
		id := r.PathValue("id")
		if body.Folder != "" {
			if _, err := t.Mail.Move(user, id, body.Folder); err != nil {
				return nil, err
			}
		}
		if body.Read != nil {
			return t.Mail.SetRead(user, id, *body.Read)
		}
		return t.Mail.Get(user, id)
	})
	handle("DELETE /v1/messages/{id}", func(r *http.Request, t Tenant, user string) (any, error) {
		return map[string]bool{"ok": true}, t.Mail.Delete(user, r.PathValue("id"))
	})
	handle("GET /v1/messages/{id}/attachments/{n}", func(r *http.Request, t Tenant, user string) (any, error) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			return nil, domain.ErrNotFound
		}
		return t.Mail.Attachment(user, r.PathValue("id"), n)
	})
	handle("GET /v1/threads/{id}", func(r *http.Request, t Tenant, user string) (any, error) {
		return t.Mail.Thread(user, r.PathValue("id"))
	})
	handle("GET /v1/search", func(r *http.Request, t Tenant, user string) (any, error) {
		return t.Mail.Find(user, r.URL.Query().Get("q"))
	})
	// Long polling, the fallback for clients without WebSockets: hold the
	// request open until there is news or a timeout.
	handle("GET /v1/events", func(r *http.Request, t Tenant, user string) (any, error) {
		after, _ := strconv.Atoi(r.URL.Query().Get("after"))
		timeout := time.After(10 * time.Second)
		for {
			events, bell := t.Hub.Since(user, after)
			if len(events) > 0 {
				return events, nil
			}
			select {
			case <-bell:
			case <-timeout:
				return []domain.Event{}, nil
			case <-r.Context().Done():
				return []domain.Event{}, nil
			}
		}
	})
	mux.HandleFunc("GET /v1/ws", func(w http.ResponseWriter, r *http.Request) {
		user := r.URL.Query().Get("user")
		t, ok := find(user)
		if !ok {
			http.Error(w, "unknown ?user=", http.StatusNotFound)
			return
		}
		serveWS(w, r, t.Hub, user)
	})
	return mux
}

func serveWS(w http.ResponseWriter, r *http.Request, hub *pubsub.Hub, user string) {
	after, _ := strconv.Atoi(r.URL.Query().Get("after"))
	conn, br, err := websocket.Upgrade(w, r)
	if err != nil {
		return
	}
	defer conn.Close()
	gone := make(chan struct{})
	go func() { // notice the client leaving
		defer close(gone)
		for {
			if op, _, err := websocket.ReadFrame(br); err != nil || op == websocket.OpClose {
				return
			}
		}
	}()
	for {
		events, bell := hub.Since(user, after)
		for _, e := range events {
			b, _ := json.Marshal(e)
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if websocket.WriteFrame(conn, websocket.OpText, b, false) != nil {
				return
			}
			after = e.Seq
		}
		select {
		case <-bell:
		case <-gone:
			return
		}
	}
}

func respond(w http.ResponseWriter, v any, err error) {
	code := 200
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			code = 404
		case errors.Is(err, domain.ErrRejected):
			code = 400
		case errors.Is(err, domain.ErrRateLimited):
			code = 429
		case errors.Is(err, domain.ErrUnavailable):
			code = 503
		default:
			code = 500
		}
		v = map[string]string{"error": err.Error()}
	}
	if data, ok := v.([]byte); ok {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment")
		w.Write(data)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
