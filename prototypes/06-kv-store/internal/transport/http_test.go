package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository"
	"prototypes/06-kv-store/internal/service"
)

func TestAPI(t *testing.T) {
	c := service.NewCluster(repository.MemoryStore{}, domain.Quorum{N: 3, W: 2, R: 2})
	for i := range 3 {
		if err := c.AddNode("n"+strconv.Itoa(i+1), "dc"+strconv.Itoa(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	srv := httptest.NewServer(NewHandler(c))
	defer srv.Close()
	do := func(method, path, body string, status int) string {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != status {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, b)
		}
		return string(b)
	}
	if body := do("PUT", "/kv/a", "one", 200); strings.Contains(body, "token") {
		t.Fatal("a write must not hand out a context", body)
	}
	var got struct {
		Values []string
		Token  string
	}
	if err := json.Unmarshal([]byte(do("GET", "/kv/a", "", 200)), &got); err != nil || got.Values[0] != "one" {
		t.Fatal(got, err)
	}
	do("PUT", "/kv/a?context="+got.Token, "two", 200)
	if body := do("GET", "/kv/a", "", 200); !strings.Contains(body, `"values":["two"]`) {
		t.Fatal(body)
	}
	do("PUT", "/kv/a?context=!!", "x", 400)
	do("PUT", "/kv/a", strings.Repeat("x", maxValue+1), 413)
	do("GET", "/kv/a?node=zz", "", 400)
	do("POST", "/admin/kill?node=n2", "", 200)
	do("POST", "/admin/kill?node=n3", "", 200)
	do("PUT", "/kv/a", "x", 503)
	do("POST", "/admin/revive?node=n2", "", 200)
	do("POST", "/admin/sync", "", 200)
	do("POST", "/admin/nope", "", 404)
	do("DELETE", "/kv/a", "", 200)
	do("GET", "/cluster", "", 200)
}
