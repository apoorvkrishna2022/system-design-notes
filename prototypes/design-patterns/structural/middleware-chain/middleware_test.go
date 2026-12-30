package main

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOrderAndShortCircuit(t *testing.T) {
	var seen []string
	tag := func(n string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = append(seen, n+">")
				next.ServeHTTP(w, r)
				seen = append(seen, "<"+n)
			})
		}
	}
	reached := false
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }),
		tag("a"), tag("b"), Auth(tokens))
	call(h, "/", "")
	if got := strings.Join(seen, " "); got != "a> b> <b <a" || reached {
		t.Fatalf("got %q reached=%v", got, reached)
	}
}

func TestProtectsEveryRoute(t *testing.T) {
	h := withChain(func(string) {})
	for _, p := range []string{"/orders", "/refunds", "/crash", "/nope"} {
		if got := call(h, p, ""); !strings.HasPrefix(got, "401") {
			t.Errorf("%s: %s", p, got)
		}
	}
	if got := call(h, "/crash", "Bearer t-asha"); !strings.HasPrefix(got, "500") {
		t.Errorf("panic: %s", got)
	}
}

func TestTokenBucket(t *testing.T) {
	now := time.Unix(0, 0)
	h := Chain(http.HandlerFunc(orders), RateLimit(1, 3, func() time.Time { return now }))
	count := func(n int) (ok int) {
		for range n {
			if strings.HasPrefix(call(h, "/", ""), "200") {
				ok++
			}
		}
		return ok
	}
	if got := count(10); got != 3 {
		t.Fatalf("burst: %d", got)
	}
	now = now.Add(2 * time.Second)
	if got := count(10); got != 2 {
		t.Fatalf("refill: %d", got)
	}
	now = now.Add(time.Hour)
	if got := count(10); got != 3 {
		t.Fatalf("cap: %d", got)
	}
}

func TestConcurrentLimit(t *testing.T) {
	h := Chain(http.HandlerFunc(orders), RateLimit(0, 5, time.Now))
	var mu sync.Mutex
	ok := 0
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			if strings.HasPrefix(call(h, "/", ""), "200") {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if ok != 5 {
		t.Fatalf("ok=%d", ok)
	}
}
