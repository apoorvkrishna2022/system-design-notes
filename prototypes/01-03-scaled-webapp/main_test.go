package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHTTPFlow(t *testing.T) {
	h, closeFn, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	srv := httptest.NewServer(h)
	defer srv.Close()
	res, err := http.PostForm(srv.URL+"/login", url.Values{"user": {"ann"}})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	_, after, ok := strings.Cut(string(body), `"Token":"`)
	if !ok {
		t.Fatalf("no token in %s", body)
	}
	token, _, _ := strings.Cut(after, `"`)
	do := func(method, path, form string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(form))
		req.Header.Set("X-Token", token)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b)
	}
	if code, b := do("POST", "/posts", "text=hi"); code != 200 {
		t.Fatal(code, b)
	}
	if _, b := do("GET", "/timeline/ann", ""); !strings.Contains(b, `"Text":"hi"`) {
		t.Fatal("post missing from timeline:", b)
	}
}
