// Sidecar: add auth, logging and metrics to a service without touching it.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
)

// legacyApp cannot be modified: no auth, no logs, no metrics.
func legacyApp() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/report" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "salary report")
	}))
}

func get(url, token string) string {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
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
	app := legacyApp()
	defer app.Close()
	fmt.Println("WITHOUT sidecar:", get(app.URL+"/report", ""))

	sc, err := NewSidecar(app.URL, "s3cret")
	if err != nil {
		log.Fatal(err)
	}
	front := httptest.NewServer(sc)
	defer front.Close()
	fmt.Println("WITH sidecar, no token:  ", get(front.URL+"/report", ""))
	fmt.Println("WITH sidecar, with token:", get(front.URL+"/report", "s3cret"))
	fmt.Println("WITH sidecar, bad path:  ", get(front.URL+"/nope", "s3cret"))
	fmt.Println("sidecar access log:", sc.Log)
	fmt.Println("sidecar metrics:", sc.Metrics())
}
