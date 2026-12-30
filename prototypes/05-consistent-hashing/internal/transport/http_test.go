package transport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
	"prototypes/05-consistent-hashing/internal/service"
)

func TestRoutes(t *testing.T) {
	c := service.NewCluster(hashring.NewRing(10, nil), 10, repository.NewLRUCache, repository.NewDatabase())
	srv := httptest.NewServer(NewHandler(c))
	defer srv.Close()
	for _, tc := range [][3]string{
		{"POST", "/nodes?name=a", "ownership"}, {"GET", "/get?key=x", `"node":"a"`}, {"GET", "/get", "missing"},
		{"GET", "/stats", "misses"}, {"GET", "/", "<svg"}, {"DELETE", "/nodes?name=a", `"vnodes":0`},
	} {
		req, _ := http.NewRequest(tc[0], srv.URL+tc[1], nil)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if !strings.Contains(string(b), tc[2]) {
			t.Fatalf("%v: %s", tc, b)
		}
	}
}
