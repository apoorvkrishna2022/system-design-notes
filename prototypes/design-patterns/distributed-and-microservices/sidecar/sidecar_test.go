package main

import (
	"net/http/httptest"
	"testing"
)

func TestSidecar(t *testing.T) {
	app := legacyApp()
	defer app.Close()
	sc, err := NewSidecar(app.URL, "t")
	if err != nil {
		t.Fatal(err)
	}
	front := httptest.NewServer(sc)
	defer front.Close()
	for _, c := range []struct{ path, token, want string }{
		{"/report", "", "401 unauthorized"},
		{"/report", "t", "200 salary report"},
		{"/x", "t", "404 404 page not found"},
	} {
		if got := get(front.URL+c.path, c.token); got != c.want {
			t.Errorf("%q", got)
		}
	}
	if m := sc.Metrics(); m[200] != 1 || m[401] != 1 || m[404] != 1 {
		t.Error(m)
	}
}
