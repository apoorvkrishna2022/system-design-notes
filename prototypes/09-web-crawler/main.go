// Command 09-web-crawler is a teaching crawler (chapter 9) that crawls a fake
// web inside its own process.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"prototypes/09-web-crawler/internal/demo"
	"prototypes/09-web-crawler/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8009", "listen address for -serve")
	flag.Parse()
	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, err := os.MkdirTemp("", "crawler-content")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("listening on http://%s (pages stored in %s)\n", *addr, dir)
	srv := &http.Server{Addr: *addr, Handler: transport.NewHandler(dir), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
