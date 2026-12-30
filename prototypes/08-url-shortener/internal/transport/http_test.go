package transport_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/08-url-shortener/internal/app"
)

func TestHTTPRedirectStatsAndRateLimit(t *testing.T) {
	a, err := app.Build(t.TempDir(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	h := a.Handler(0.001, 1, http.StatusFound)
	post := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/data/shorten",
			strings.NewReader(`{"longUrl":"https://example.com/x","alias":"xyz"}`)))
		return w
	}
	if w := post(); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if w := post(); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("want 429 with Retry-After, got", w.Code)
	}
	for _, path := range []string{"/xyz", "/api/v1/xyz"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusFound || w.Header().Get("Location") != "https://example.com/x" {
			t.Fatal(path, w.Code)
		}
	}
	a.Analytics.Flush()
	if st, _ := a.Analytics.Stats("xyz"); st.Clicks != 2 || st.UniqueVisitors != 1 {
		t.Fatalf("%+v", st)
	}
}
