// Package transport exposes both designs over HTTP: /v1/wallet (sharded, with
// 2pc|tcc|saga) and /v1/es (event sourced). No business logic here.
package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"prototypes/27-digital-wallet/internal/domain"
	"prototypes/27-digital-wallet/internal/repository"
	"prototypes/27-digital-wallet/internal/service"
)

type transferRequest struct {
	domain.Command
	Protocol domain.Protocol `json:"protocol"`
}

// NewHandler wires the routes.
func NewHandler(c *repository.Cluster, co *service.Coordinator, led *service.Ledger, view *service.ReadModel) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, err error) {
		reply(w, code, map[string]string{"status": "failed", "error": err.Error()})
	}
	ok := func(w http.ResponseWriter, tx string) {
		reply(w, 200, map[string]string{"status": "success", "transaction_id": tx})
	}
	decode := func(w http.ResponseWriter, r *http.Request) (t transferRequest, valid bool) {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&t); err != nil {
			fail(w, 400, err)
			return t, false
		}
		return t, true
	}
	mux.HandleFunc("POST /v1/wallet/balance_transfer", func(w http.ResponseWriter, r *http.Request) {
		t, valid := decode(w, r)
		if !valid {
			return
		}
		if t.Amount <= 0 {
			fail(w, 400, domain.ErrInvalid)
			return
		}
		if t.Protocol == "" {
			t.Protocol = domain.TCC
		}
		if err := co.Transfer(t.TxID, t.Protocol, domain.Move(t.From, t.To, t.Amount)); err != nil {
			fail(w, 422, err)
			return
		}
		ok(w, t.TxID)
	})
	mux.HandleFunc("GET /v1/wallet/{account}", func(w http.ResponseWriter, r *http.Request) {
		a := r.PathValue("account")
		bal, found := c.Balance(a)
		if !found {
			fail(w, 404, domain.ErrNoAccount)
			return
		}
		reply(w, 200, map[string]any{"account": a, "balance_cents": bal, "shard": c.ShardOf(a)})
	})
	mux.HandleFunc("POST /v1/es/transfer", func(w http.ResponseWriter, r *http.Request) {
		t, valid := decode(w, r)
		if !valid {
			return
		}
		errs, err := led.Execute(t.Command)
		if err != nil {
			fail(w, 500, err)
			return
		}
		if errs[0] != nil {
			fail(w, 422, errs[0])
			return
		}
		select { // act as the reverse proxy: answer when the read side has it
		case <-view.Wait(t.TxID):
			ok(w, t.TxID)
		case <-time.After(2 * time.Second):
			reply(w, 202, map[string]string{"status": "accepted"})
		}
	})
	mux.HandleFunc("GET /v1/es/balance/{account}", func(w http.ResponseWriter, r *http.Request) {
		a := r.PathValue("account")
		if at := r.URL.Query().Get("at"); at != "" {
			seq, err := strconv.ParseUint(at, 10, 64)
			if err != nil {
				fail(w, 400, err)
				return
			}
			reply(w, 200, map[string]any{"account": a, "at_seq": seq, "balance_cents": led.BalanceAt(a, seq)})
			return
		}
		bal, seq, stmt := view.Query(a)
		reply(w, 200, map[string]any{"account": a, "balance_cents": bal, "as_of_seq": seq, "statement": stmt})
	})
	return mux
}
