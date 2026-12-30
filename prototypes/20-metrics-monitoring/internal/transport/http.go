package transport

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/exposition"
	"prototypes/20-metrics-monitoring/internal/queue"
	"prototypes/20-metrics-monitoring/internal/service"
)

// API is what the HTTP handlers need.
type API struct {
	Queue   *queue.Queue
	Queries *service.QueryService
	Manager *service.Manager
	Now     func() int64
	Alerts  func() any                // current alerts and notifications
	Metrics func() map[string]float64 // the system's own /metrics
	// AdminToken guards silences: muting alerts is a restricted operation.
	AdminToken string
}

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		v = map[string]string{"error": err.Error()}
	}
	json.NewEncoder(w).Encode(v)
}

func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, exposition.Format(a.Metrics()))
	})
	mux.HandleFunc("POST /push", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		accepted := 0
		for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
			l, v, perr := exposition.ParseLine(line)
			if perr != nil {
				err = errors.Join(err, perr)
				continue
			}
			a.Queue.Publish(domain.LabeledSample{Labels: l, Sample: domain.Sample{T: a.Now(), V: v}})
			accepted++
		}
		reply(w, map[string]int{"accepted": accepted}, err)
	})
	mux.HandleFunc("GET /query", func(w http.ResponseWriter, r *http.Request) {
		v, hit, err := a.Queries.Cached(r.URL.Query().Get("q"), a.Now())
		reply(w, map[string]any{"result": v, "cached": hit}, err)
	})
	mux.HandleFunc("GET /alerts", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, a.Alerts(), nil)
	})
	mux.HandleFunc("POST /silences", func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(got, []byte("Bearer "+a.AdminToken)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		name := r.URL.Query().Get("alertname")
		mins, err := strconv.Atoi(r.URL.Query().Get("minutes"))
		if err == nil {
			a.Manager.Silence(domain.Silence{Matchers: []domain.Matcher{{Name: "alertname", Value: name}},
				Until: a.Now() + int64(mins)*domain.Minute})
		}
		reply(w, map[string]any{"silenced": name, "minutes": mins}, err)
	})
	return mux
}
