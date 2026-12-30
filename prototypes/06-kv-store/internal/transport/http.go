// Package transport is the HTTP face of the cluster. The causal context travels
// as an opaque base64 token, so clients do not need to understand vector clocks.
package transport

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/service"
)

// maxValue follows the chapter's assumption of small (under 10 KB) values.
const maxValue = 10 << 10

type handler struct{ c *service.Cluster }

type response struct {
	domain.Result
	Values   []string `json:"values"`
	Siblings []string `json:"siblingClocks,omitempty"`
	Token    string   `json:"token,omitempty"` // only reads return one
}

// NewHandler builds the routes.
func NewHandler(c *service.Cluster) http.Handler {
	h := handler{c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /kv/{key}", h.get)
	mux.HandleFunc("PUT /kv/{key}", h.put)
	mux.HandleFunc("DELETE /kv/{key}", h.delete)
	mux.HandleFunc("GET /cluster", h.status)
	mux.HandleFunc("POST /admin/{action}", h.admin)
	return mux
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrQuorum):
		status = http.StatusServiceUnavailable
	case errors.Is(err, domain.ErrUnknownNode):
		status = http.StatusBadRequest
	}
	reply(w, status, map[string]string{"error": err.Error()})
}

// answer renders a result. Only a read hands out a context token, because only a
// read proves which siblings the client has seen.
func answer(w http.ResponseWriter, res domain.Result, read bool, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	raw, err := json.Marshal(res.Context)
	if err != nil {
		fail(w, err)
		return
	}
	out := response{Result: res, Values: domain.Values(res.Versions)}
	if read {
		out.Token = base64.RawURLEncoding.EncodeToString(raw)
	} else {
		out.Context = nil
	}
	for _, v := range res.Versions {
		out.Siblings = append(out.Siblings, v.Clock().String())
	}
	reply(w, http.StatusOK, out)
}

// context decodes ?context=<token>; absent means a blind write.
func context(w http.ResponseWriter, r *http.Request) (domain.VClock, bool) {
	token := r.URL.Query().Get("context")
	if token == "" {
		return nil, true
	}
	var v domain.VClock
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err == nil {
		err = json.Unmarshal(raw, &v)
	}
	if err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "bad context token"})
	}
	return v, err == nil
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	res, err := h.c.Get(r.URL.Query().Get("node"), r.PathValue("key"))
	answer(w, res, true, err)
}

func (h handler) put(w http.ResponseWriter, r *http.Request) {
	ctx, ok := context(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxValue))
	if err != nil {
		reply(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "value too large"})
		return
	}
	res, err := h.c.Put(r.URL.Query().Get("node"), r.PathValue("key"), string(body), ctx)
	answer(w, res, false, err)
}

func (h handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx, ok := context(w, r)
	if !ok {
		return
	}
	res, err := h.c.Delete(r.URL.Query().Get("node"), r.PathValue("key"), ctx)
	answer(w, res, false, err)
}

func (h handler) status(w http.ResponseWriter, _ *http.Request) {
	st, err := h.c.Status()
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, st)
}

func (h handler) admin(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("node")
	var err error
	switch r.PathValue("action") {
	case "kill":
		err = h.c.Kill(id)
	case "revive":
		err = h.c.Revive(id)
	case "wipe":
		err = h.c.Wipe(id)
	case "partition":
		err = h.c.Partition(strings.Split(r.URL.Query().Get("nodes"), ",")...)
	case "heal":
		err = h.c.Partition()
	case "sync":
		st, err := h.c.AntiEntropy()
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, st)
		return
	default:
		reply(w, http.StatusNotFound, map[string]string{"error": "unknown action"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	h.status(w, r)
}
