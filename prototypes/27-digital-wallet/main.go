// Command 27-digital-wallet is a teaching prototype of a wallet service:
// transfers across shards (2PC, TC/C, Saga) and an event-sourced ledger.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/27-digital-wallet/internal/demo"
	"prototypes/27-digital-wallet/internal/repository"
	"prototypes/27-digital-wallet/internal/service"
	"prototypes/27-digital-wallet/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8027", "listen address")
	flag.Parse()
	if err := run(*serve, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(serve bool, addr string) error {
	dir, err := os.MkdirTemp("", "wallet-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if !serve {
		return demo.Run(os.Stdout, dir)
	}
	// repositories -> services -> handlers
	cluster, coordinator := demo.NewWallets(time.Millisecond)
	events, err := repository.OpenFileEventLog(filepath.Join(dir, "events.log"))
	if err != nil {
		return err
	}
	ledger, _, err := service.NewLedger(events, repository.FileSnapshots{Path: filepath.Join(dir, "snapshot.json")})
	if err != nil {
		return err
	}
	view := service.NewReadModel(5 * time.Millisecond)
	ledger.Subscribe(view)
	fmt.Println("listening on http://" + addr)
	srv := &http.Server{Addr: addr, Handler: transport.NewHandler(cluster, coordinator, ledger, view), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
