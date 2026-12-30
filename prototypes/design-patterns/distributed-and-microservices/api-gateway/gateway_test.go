package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGateway(t *testing.T) {
	back := service("orders")
	defer back.Close()
	now := time.Unix(0, 0)
	gw, err := NewGateway(map[string]string{"/orders": back.URL}, map[string]string{"k": "u1"},
		NewTokenBucket(1, 2, func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	do := func(path, key string) (int, string) {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("X-API-Key", key)
		r.Header.Set("X-User-ID", "attacker")
		w := httptest.NewRecorder()
		gw.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	if c, _ := do("/orders/1", "bad"); c != http.StatusUnauthorized {
		t.Fatalf("bad key: %d", c)
	}
	if c, body := do("/orders/1", "k"); c != 200 || !strings.HasSuffix(body, "for u1") {
		t.Fatalf("spoofed identity must be overwritten: %d %q", c, body)
	}
	if c, _ := do("/ordersX", "k"); c != http.StatusNotFound {
		t.Fatalf("prefix must match whole segment: %d", c)
	}
	if c, _ := do("/orders/1", "k"); c != http.StatusTooManyRequests {
		t.Fatalf("want 429, got %d", c)
	}
	now = now.Add(time.Second)
	if c, _ := do("/orders/1", "k"); c != 200 {
		t.Fatalf("bucket should refill: %d", c)
	}
}
