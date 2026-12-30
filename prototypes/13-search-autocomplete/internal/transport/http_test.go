package transport

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
)

func TestSuggestEndpoint(t *testing.T) {
	h := NewHandler(Deps{
		Suggest: func(p string) ([]domain.Suggestion, error) { return []domain.Suggestion{{Query: p + "x"}}, nil },
		Record:  func(string, time.Time) error { return nil },
	})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/suggest?q=tw", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"twx"`) || w.Header().Get("Cache-Control") == "" {
		t.Fatal(w.Code, w.Body)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/search", strings.NewReader("nonsense")))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
