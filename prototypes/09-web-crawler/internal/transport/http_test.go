package transport

import (
	"net/http/httptest"
	"testing"
)

func TestEndpoints(t *testing.T) {
	h := NewHandler(t.TempDir())
	for _, req := range [][2]string{{"POST", "/crawl"}, {"GET", "/pages"}, {"GET", "/site/news.test/story/1"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(req[0], req[1], nil))
		if w.Code != 200 {
			t.Fatal(req, w.Code, w.Body)
		}
	}
}
