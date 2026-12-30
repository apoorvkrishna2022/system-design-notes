package transport

import (
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/16-proximity-service/internal/repository"
	"prototypes/16-proximity-service/internal/service"
)

func TestAPI(t *testing.T) {
	repo := repository.NewMemoryBusinesses()
	lbs := service.NewLBS(repo, repository.NewGeohashIndex(), repository.NewQuadtreeIndex())
	h := NewHandler(lbs, service.NewBusinesses(repo))
	do := func(method, url, body string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
		return rec.Code, rec.Body.String()
	}
	if c, _ := do("POST", "/v1/businesses", `{"name":"x","location":{"lat":1,"lon":2}}`); c != 200 {
		t.Fatal(c)
	}
	do("POST", "/admin/sync", "")
	if _, body := do("GET", "/v1/search/nearby?latitude=1&longitude=2", ""); !strings.Contains(body, `"name":"x"`) {
		t.Fatal(body)
	}
	if c, _ := do("GET", "/v1/search/nearby?latitude=999&longitude=2", ""); c != 400 {
		t.Fatal(c)
	}
	if c, _ := do("DELETE", "/v1/businesses/1", ""); c != 200 {
		t.Fatal(c)
	}
	if c, _ := do("GET", "/v1/businesses/1", ""); c != 404 {
		t.Fatal(c)
	}
}
