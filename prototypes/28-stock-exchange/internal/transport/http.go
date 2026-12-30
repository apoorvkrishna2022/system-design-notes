package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/marketdata"
	"prototypes/28-stock-exchange/internal/ratelimit"
	"prototypes/28-stock-exchange/internal/service"
)

type orderRequest struct {
	User    string `json:"user"`
	Symbol  string `json:"symbol"`
	Side    string `json:"side"`
	Price   int64  `json:"price_cents"`
	Qty     int64  `json:"quantity"`
	OrderID uint64 `json:"order_id"`
}

// NewHandler serves the chapter's REST API.
func NewHandler(x *service.Exchange, md *marketdata.Publisher) http.Handler {
	var mu sync.Mutex
	limits := map[string]*ratelimit.Bucket{} // per user
	allow := func(user string) bool {
		mu.Lock()
		defer mu.Unlock()
		b := limits[user]
		if b == nil {
			if len(limits) >= 10_000 {
				return false
			}
			b = ratelimit.New(20, 10, time.Now())
			limits[user] = b
		}
		return b.Allow(time.Now())
	}
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, code int, err error) {
		reply(w, code, map[string]string{"error": err.Error()})
	}
	submit := func(w http.ResponseWriter, r *http.Request, typ domain.CommandType) {
		var in orderRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
			fail(w, 400, err)
			return
		}
		if !allow(in.User) {
			reply(w, 429, map[string]string{"error": "rate limited"})
			return
		}
		side := map[string]domain.Side{"buy": domain.Buy, "sell": domain.Sell}[in.Side]
		c, events, err := x.Submit(domain.Command{Type: typ, User: in.User, Symbol: in.Symbol, Side: side,
			Price: in.Price, Qty: in.Qty, OrderID: in.OrderID})
		if err != nil {
			fail(w, 400, err)
			return
		}
		reply(w, 200, map[string]any{"order_id": c.Seq, "events": events})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/order", func(w http.ResponseWriter, r *http.Request) { submit(w, r, domain.NewOrder) })
	mux.HandleFunc("POST /v1/order/cancel", func(w http.ResponseWriter, r *http.Request) { submit(w, r, domain.CancelOrder) })
	mux.HandleFunc("GET /marketdata/orderBook/L2", func(w http.ResponseWriter, r *http.Request) {
		symbol := r.URL.Query().Get("symbol")
		depth, err := strconv.Atoi(r.URL.Query().Get("depth"))
		if err != nil {
			depth = 5
		}
		reply(w, 200, map[string]any{"bids": md.Depth(symbol, domain.Buy, depth), "asks": md.Depth(symbol, domain.Sell, depth)})
	})
	mux.HandleFunc("GET /marketdata/candles", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"candles": md.Candles(r.URL.Query().Get("symbol"))})
	})
	mux.HandleFunc("GET /execution", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		id, _ := strconv.ParseUint(q.Get("orderId"), 10, 64)
		start, _ := strconv.ParseInt(q.Get("startTime"), 10, 64)
		end, _ := strconv.ParseInt(q.Get("endTime"), 10, 64)
		reply(w, 200, map[string]any{"executions": x.Executions().Query(q.Get("symbol"), id, start, end)})
	})
	mux.HandleFunc("GET /v1/account/{user}", func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		var err error
		x.View(func(c *service.Core) { body, err = json.Marshal(c.Account(r.PathValue("user"))) })
		if err != nil {
			fail(w, 500, err)
			return
		}
		reply(w, 200, json.RawMessage(body))
	})
	return mux
}
