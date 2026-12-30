// Command 08-url-shortener is a teaching URL shortener (chapter 8).
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/08-url-shortener/internal/app"
	"prototypes/08-url-shortener/internal/demo"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8008", "listen address for -serve")
	dir := flag.String("data", filepath.Join(os.TempDir(), "url-shortener-data"), "data directory for -serve")
	status := flag.Int("redirect", http.StatusFound, "redirect status: 301 or 302")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *status != 301 && *status != 302 {
		log.Fatal("-redirect must be 301 or 302")
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		log.Fatal(err)
	}
	a, err := app.Build(*dir, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("listening on http://%s (data in %s, redirects use %d)\n", *addr, *dir, *status)
	srv := &http.Server{Addr: *addr, Handler: a.Handler(5, 10, *status), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
