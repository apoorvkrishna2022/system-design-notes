package transport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"prototypes/24-object-storage/internal/cluster"
	"prototypes/24-object-storage/internal/hashring"
	"prototypes/24-object-storage/internal/repository"
	"prototypes/24-object-storage/internal/service"
)

func TestHTTP(t *testing.T) {
	dir := t.TempDir()
	nodes, err := cluster.New(6, 3, func(id string) (repository.BlobRepository, error) {
		return repository.NewSegmentStore(filepath.Join(dir, id), 64<<10)
	})
	if err != nil {
		t.Fatal(err)
	}
	s := service.NewObjects(repository.NewBuckets(), repository.NewShardedObjects(4, hashring.Hash),
		repository.NewUploads(), service.NewDataStore(nodes, repository.NewPlacements()))
	srv := httptest.NewServer(Handler(s))
	defer srv.Close()
	do := func(method, path, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, _ := do("PUT", "/web", ""); code != 200 {
		t.Fatal(code)
	}
	if code, _ := do("PUT", "/web", ""); code != 409 {
		t.Fatal("duplicate bucket:", code)
	}
	do("PUT", "/web/a/b.txt", "hello")
	if code, body := do("GET", "/web/a/b.txt", ""); code != 200 || body != "hello" {
		t.Fatal(code, body)
	}
	if code, _ := do("GET", "/web/missing", ""); code != 404 {
		t.Fatal(code)
	}
}
