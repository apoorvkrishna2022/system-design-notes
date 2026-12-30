// API gateway: one front door for several services of a food-delivery backend.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

func service(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("X-User-ID")
		if user == "" {
			user = "(anyone!)"
		}
		fmt.Fprintf(w, "%s served %s for %s", name, r.URL.Path, user)
	}))
}

func call(url, key string) string {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return fmt.Sprintf("%d %s", res.StatusCode, strings.TrimSpace(string(b)))
}

func main() {
	orders, menus, payments := service("orders"), service("menus"), service("payments")
	defer orders.Close()
	defer menus.Close()
	defer payments.Close()

	fmt.Println("WITHOUT a gateway: the client knows 3 addresses; each service must do its own auth (none does).")
	for _, s := range []*httptest.Server{orders, menus, payments} {
		fmt.Println("  ", s.URL, "->", call(s.URL+"/x", ""))
	}

	gw, err := NewGateway(
		map[string]string{"/orders": orders.URL, "/menus": menus.URL, "/payments": payments.URL},
		map[string]string{"key-asha": "asha"},
		NewTokenBucket(1, 3, time.Now))
	if err != nil {
		log.Fatal(err)
	}
	front := httptest.NewServer(gw)
	defer front.Close()

	fmt.Println("WITH a gateway: one address, auth and rate limit enforced once.")
	fmt.Println("   no key    ->", call(front.URL+"/orders/7", ""))
	for _, p := range []string{"/orders/7", "/menus/3", "/payments/9", "/orders/8", "/orders/9"} {
		fmt.Printf("   %-11s -> %s\n", p, call(front.URL+p, "key-asha"))
	}
}
