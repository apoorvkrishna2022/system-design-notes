package transport

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/service"
)

// Outage lets the server simulate a provider going down.
type Outage interface{ SetDown(bool) }

// Handler serves the API. Only POST /v1/notifications needs an AppKey in this
// prototype; a real deployment authenticates every endpoint.
func Handler(s *service.Notifications, auth *Auth, outages map[domain.Channel]Outage) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, err error) {
		reply(w, code, map[string]string{"error": err.Error()})
	}
	user := func(w http.ResponseWriter, id string) bool {
		if _, ok := s.Users.Get(id); !ok {
			fail(w, 404, errors.New("unknown user"))
			return false
		}
		return true
	}

	mux.HandleFunc("POST /v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			fail(w, 413, err)
			return
		}
		if err := auth.Verify(r.Header.Get("X-App-Key"), r.Header.Get("X-Timestamp"), r.Header.Get("X-Signature"), body); err != nil {
			fail(w, 401, err)
			return
		}
		var req domain.Request
		if err := json.Unmarshal(body, &req); err != nil {
			fail(w, 400, err)
			return
		}
		res, err := s.Accept(req)
		switch {
		case errors.Is(err, domain.ErrDuplicate):
			fail(w, 409, err)
		case errors.Is(err, domain.ErrRateLimited):
			fail(w, 429, err)
		case errors.Is(err, domain.ErrBadRequest):
			fail(w, 400, err)
		case err != nil:
			fail(w, 500, err)
		default:
			reply(w, 202, res) // accepted, not yet delivered
		}
	})
	mux.HandleFunc("GET /v1/status", func(w http.ResponseWriter, r *http.Request) {
		st, ok := s.Delivery.Status.Get(r.URL.Query().Get("id"))
		if !ok {
			fail(w, 404, errors.New("unknown delivery id"))
			return
		}
		reply(w, 200, map[string]domain.Status{"status": st})
	})
	mux.HandleFunc("GET /v1/stats", func(w http.ResponseWriter, r *http.Request) {
		depth := map[domain.Channel][2]int{}
		for _, ch := range domain.AllChannels {
			ready, waiting := s.Delivery.Depth(ch)
			depth[ch] = [2]int{ready, waiting}
		}
		reply(w, 200, map[string]any{"events": s.Events.Snapshot(), "queue_ready_and_waiting": depth,
			"dead_letters": s.Delivery.Status.DeadLetters()})
	})
	mux.HandleFunc("PUT /v1/users/{id}/settings", func(w http.ResponseWriter, r *http.Request) {
		id, q := r.PathValue("id"), r.URL.Query()
		if !user(w, id) {
			return
		}
		s.Users.Update(id, func(u *domain.User) { u.OptOut[q.Get("category")+"/"+q.Get("channel")] = q.Get("enabled") == "false" })
		u, _ := s.Users.Get(id)
		reply(w, 200, u)
	})
	mux.HandleFunc("POST /v1/users/{id}/devices", func(w http.ResponseWriter, r *http.Request) {
		var d domain.Device
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&d); err != nil || d.Token == "" ||
			(d.Platform != domain.IOSPush && d.Platform != domain.AndroidPush) {
			fail(w, 400, errors.New("need token and platform ios_push or android_push"))
			return
		}
		id := r.PathValue("id")
		if !user(w, id) {
			return
		}
		service.AddDevice(s.Users, id, d)
		u, _ := s.Users.Get(id)
		reply(w, 201, u)
	})
	mux.HandleFunc("PUT /v1/providers/{channel}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := outages[domain.Channel(r.PathValue("channel"))]
		if !ok {
			fail(w, 404, errors.New("unknown channel"))
			return
		}
		p.SetDown(r.URL.Query().Get("down") == "true")
		reply(w, 200, map[string]string{"ok": "true"})
	})
	// The link a user taps in a message: GET /t/open?id=<delivery id>
	mux.HandleFunc("GET /t/{event}", func(w http.ResponseWriter, r *http.Request) {
		id, event := r.URL.Query().Get("id"), r.PathValue("event")
		if _, ok := s.Delivery.Status.Get(id); !ok || (event != "open" && event != "click") {
			fail(w, 404, errors.New("unknown event or delivery"))
			return
		}
		s.Events.RecordOnce(event, id)
		reply(w, 200, map[string]string{"recorded": event})
	})
	return mux
}
