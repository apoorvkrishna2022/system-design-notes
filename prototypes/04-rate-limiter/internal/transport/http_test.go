package transport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/04-rate-limiter/internal/repository"
	"prototypes/04-rate-limiter/internal/service"
)

func TestHeadersAnd429(t *testing.T) {
	rules, err := repository.NewRules([]byte(repository.DefaultRules))
	if err != nil {
		t.Fatal(err)
	}
	h := NewMux(&Gateway{service.New(repository.NewMemory(), rules), http.HandlerFunc(Backend)})
	send := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", "alice")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for i := 0; i < 5; i++ {
		if c := send("GET", "/login", "").Code; c != 200 {
			t.Fatalf("login %d: %d", i, c)
		}
	}
	rec := send("GET", "/login", "")
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "60" || rec.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if rec := send("PUT", "/admin/rules", `{"rules":[]}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if c := send("GET", "/login", "").Code; c != 200 {
		t.Fatal("reload did not apply:", c)
	}
}
