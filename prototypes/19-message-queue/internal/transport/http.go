package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/service"
)

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		code := http.StatusBadRequest
		switch {
		case errors.Is(err, domain.ErrStaleMember), errors.Is(err, domain.ErrRebalancing):
			code = http.StatusConflict
		case errors.Is(err, domain.ErrOffline), errors.Is(err, domain.ErrNotEnough), errors.Is(err, domain.ErrAckTimeout):
			code = http.StatusServiceUnavailable
		}
		w.WriteHeader(code)
		v = map[string]string{"error": err.Error()}
	}
	json.NewEncoder(w).Encode(v)
}

// NewHandler is the HTTP API.
func NewHandler(c *service.Cluster, co *service.Coordinator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /topics/{topic}/messages", func(w http.ResponseWriter, r *http.Request) {
		value, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			reply(w, nil, err)
			return
		}
		p := service.NewProducer(c)
		p.Idempotent = false // every request is a new, independent producer
		switch r.URL.Query().Get("acks") {
		case "0":
			p.Acks = domain.AcksNone
		case "1":
			p.Acks = domain.AcksLeader
		}
		part, off, err := p.Send(r.PathValue("topic"), r.URL.Query().Get("key"), string(value))
		reply(w, map[string]any{"partition": part, "offset": off}, err)
	})
	mux.HandleFunc("GET /topics/{topic}/partitions/{p}/messages", func(w http.ResponseWriter, r *http.Request) {
		part, err := strconv.Atoi(r.PathValue("p"))
		if err != nil {
			reply(w, nil, err)
			return
		}
		off, _ := strconv.ParseUint(r.URL.Query().Get("offset"), 10, 64)
		recs, next, err := c.Fetch(r.PathValue("topic"), part, off, 100, r.URL.Query().Get("tag"))
		type out struct {
			Offset     uint64
			Key, Value string
		}
		msgs := []out{}
		for _, m := range recs {
			msgs = append(msgs, out{m.Offset, m.Key, string(m.Value)})
		}
		reply(w, map[string]any{"messages": msgs, "next_offset": next}, err)
	})
	mux.HandleFunc("GET /topics/{topic}", func(w http.ResponseWriter, r *http.Request) {
		reply(w, c.Describe(r.PathValue("topic")), nil)
	})
	mux.HandleFunc("POST /brokers/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err == nil {
			switch r.PathValue("action") {
			case "kill":
				err = c.Kill(id)
			case "restart":
				err = c.Restart(id)
			default:
				err = fmt.Errorf("unknown action")
			}
		}
		reply(w, map[string]any{"events": c.DrainEvents()}, err)
	})
	mux.HandleFunc("POST /groups/{g}/members/{m}", func(w http.ResponseWriter, r *http.Request) {
		g, m := r.PathValue("g"), r.PathValue("m")
		co.Expire()
		gen, err := co.Join(g, r.URL.Query().Get("topic"), m)
		a, ready := co.Assignment(g, m)
		reply(w, map[string]any{"generation": gen, "ready": ready, "partitions": a}, err)
	})
	mux.HandleFunc("POST /groups/{g}/members/{m}/commit", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		gen, err1 := strconv.Atoi(q.Get("generation"))
		part, err2 := strconv.Atoi(q.Get("partition"))
		off, err3 := strconv.ParseUint(q.Get("offset"), 10, 64)
		err := errors.Join(err1, err2, err3)
		if err == nil {
			err = co.Commit(r.PathValue("g"), r.PathValue("m"), gen, part, off)
		}
		reply(w, map[string]any{"committed": off}, err)
	})
	return mux
}
