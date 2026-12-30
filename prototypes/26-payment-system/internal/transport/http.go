// Package transport exposes the service over HTTP. No business logic here.
package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"prototypes/26-payment-system/internal/domain"
	"prototypes/26-payment-system/internal/ratelimit"
	"prototypes/26-payment-system/internal/service"
)

// NewHandler builds the API. One mutex serializes requests and the virtual
// clock, which stands for database transactions.
func NewHandler(p *service.Payments, settlement func() string) http.Handler {
	var mu sync.Mutex
	limit := ratelimit.New(20, 5, time.Now())
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, err error) {
		reply(w, code, map[string]string{"error": err.Error()})
	}
	handle := func(pattern string, fn func(w http.ResponseWriter, r *http.Request, body []byte)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
			if err != nil {
				fail(w, 413, err)
				return
			}
			if r.Method == http.MethodPost && !limit.Allow(time.Now()) {
				w.Header().Set("Retry-After", "1")
				reply(w, 429, map[string]string{"error": "rate limited"})
				return
			}
			mu.Lock()
			defer mu.Unlock()
			fn(w, r, body)
		})
	}
	handle("POST /v1/payments", func(w http.ResponseWriter, r *http.Request, body []byte) {
		code, resp := p.Create(r.Header.Get("Idempotency-Key"), body)
		reply(w, code, json.RawMessage(resp))
	})
	handle("GET /v1/payments/{id}", func(w http.ResponseWriter, r *http.Request, _ []byte) {
		if o, ok := p.Orders.Get(r.PathValue("id")); ok {
			reply(w, 200, o)
			return
		}
		fail(w, 404, domain.ErrNotFound)
	})
	handle("GET /v1/ledger", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		var sum domain.Cents
		balances := p.Ledger.Balances()
		for _, v := range balances {
			sum += v
		}
		reply(w, 200, map[string]any{"balances_cents": balances, "trial_balance": sum})
	})
	handle("GET /v1/wallets", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		reply(w, 200, p.Wallet.Balances())
	})
	handle("GET /v1/dlq", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		reply(w, 200, p.Broker.DLQ)
	})
	handle("POST /v1/payouts", func(w http.ResponseWriter, _ *http.Request, body []byte) {
		var in struct{ ID, Seller, Amount string }
		if err := json.Unmarshal(body, &in); err != nil || in.ID == "" {
			reply(w, 400, map[string]string{"error": "need id, seller, amount"})
			return
		}
		amount, err := domain.ParseAmount(in.Amount)
		if err == nil {
			err = p.Payout(in.ID, in.Seller, amount)
		}
		if err != nil {
			fail(w, 422, err)
			return
		}
		reply(w, 200, map[string]string{"status": "paid"})
	})
	handle("POST /v1/reconcile", func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		m, err := p.Reconcile(settlement())
		if err != nil {
			fail(w, 500, err)
			return
		}
		reply(w, 200, map[string]any{"mismatches": m})
	})
	handle("POST /webhooks/psp", func(w http.ResponseWriter, r *http.Request, body []byte) {
		if err := p.Webhook(r.Header.Get("PSP-Signature"), body); err != nil {
			fail(w, 400, err)
			return
		}
		reply(w, 200, map[string]bool{"received": true})
	})
	// Drive the virtual clock from the wall clock so retries and webhooks happen.
	go func() {
		start, base := time.Now(), p.Sim.Now()
		for range time.Tick(100 * time.Millisecond) {
			mu.Lock()
			p.Sim.RunUntil(base + time.Since(start))
			mu.Unlock()
		}
	}()
	return mux
}
