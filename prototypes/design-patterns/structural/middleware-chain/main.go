// Demo of a middleware chain in front of an orders API. It runs in-process with
// httptest, so no port is opened.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

var tokens = map[string]string{"Bearer t-asha": "asha"}

func orders(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "order list") }
func crash(http.ResponseWriter, *http.Request)      { panic("nil pointer somewhere") }

// Without a chain every handler repeats the checks. refunds was added in a
// hurry and has none.
func withoutMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := tokens[r.Header.Get("Authorization")]; !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		orders(w, r)
	})
	mux.HandleFunc("GET /refunds", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "all refunds") // BUG: no auth
	})
	return mux
}

func withChain(logf func(string)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", orders)
	mux.HandleFunc("GET /refunds", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "all refunds") })
	mux.HandleFunc("GET /crash", crash)
	// Outermost first: log everything, including what the inner layers reject.
	return Chain(mux, Logging(logf), Recover, Auth(tokens), RateLimit(1, 3, time.Now))
}

func call(h http.Handler, path, token string) string {
	r := httptest.NewRequest("GET", path, nil)
	if token != "" {
		r.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return fmt.Sprintf("%d %s", w.Code, strings.TrimSpace(w.Body.String()))
}

func main() {
	fmt.Println("WITHOUT chain, anonymous caller")
	old := withoutMux()
	for _, p := range []string{"/orders", "/refunds"} {
		fmt.Printf("  %-9s %s\n", p, call(old, p, ""))
	}

	fmt.Println("\nWITH chain: log -> recover -> auth -> rate limit -> handler")
	var logs []string
	h := withChain(func(s string) { logs = append(logs, s) })
	fmt.Println("  anonymous /refunds ->", call(h, "/refunds", ""))
	fmt.Println("  asha      /crash   ->", call(h, "/crash", "Bearer t-asha"))
	// Burst is 3 and /crash already spent one token.
	fmt.Println("  (rate limit: burst 3, and /crash already used one token)")
	for i := 1; i <= 4; i++ {
		fmt.Printf("  asha      /orders #%d -> %s\n", i, call(h, "/orders", "Bearer t-asha"))
	}
	fmt.Println("  access log:")
	for _, l := range logs {
		fmt.Println("   ", l)
	}

	fmt.Println("\nWRONG ORDER: auth outside logging")
	n := 0
	bad := Chain(http.HandlerFunc(orders), Auth(tokens), Logging(func(string) { n++ }))
	for range 100 {
		call(bad, "/orders", "Bearer guess")
	}
	fmt.Printf("  100 failed logins, log lines written: %d\n", n)
}
