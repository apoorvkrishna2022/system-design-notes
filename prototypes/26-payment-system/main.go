// Command 26-payment-system is a teaching prototype of a payment backend:
// pay-in, pay-out, double-entry ledger, wallet, a fake PSP and reconciliation.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/26-payment-system/internal/demo"
	"prototypes/26-payment-system/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8026", "listen address")
	flag.Parse()
	if err := run(*serve, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(serve bool, addr string) error {
	dir, err := os.MkdirTemp("", "payments-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if !serve {
		return demo.Run(os.Stdout, dir)
	}
	w, err := demo.NewWorld(filepath.Join(dir, "ledger.journal"), log.Printf)
	if err != nil {
		return err
	}
	fmt.Println("listening on http://" + addr)
	srv := &http.Server{Addr: addr, Handler: transport.NewHandler(w.Service, w.PSP.Settlement), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
