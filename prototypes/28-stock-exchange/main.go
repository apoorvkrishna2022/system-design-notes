// Command 28-stock-exchange is a teaching prototype of an exchange: sequencer,
// matching engine, risk checks, market data, failover and a FIX-style gateway.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/28-stock-exchange/internal/demo"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8028", "HTTP listen address")
	fixAddr := flag.String("fix", "", "also serve FIX on this TCP address, e.g. 127.0.0.1:9028")
	flag.Parse()
	if err := run(*serve, *addr, *fixAddr); err != nil {
		log.Fatal(err)
	}
}

func run(serve bool, addr, fixAddr string) error {
	dir, err := os.MkdirTemp("", "exchange-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if !serve {
		return demo.Run(os.Stdout, dir)
	}
	// repositories -> services -> handlers
	cmdLog, err := repository.OpenMmapLog(filepath.Join(dir, "commands.mmap"), 1_000_000)
	if err != nil {
		return err
	}
	defer cmdLog.Close()
	w, err := demo.NewWorld(cmdLog, func() int64 { return time.Now().UnixNano() })
	if err != nil {
		return err
	}
	if fixAddr != "" {
		l, err := net.Listen("tcp", fixAddr)
		if err != nil {
			return err
		}
		go func() { log.Print(transport.ServeFIX(l, w.Exchange)) }()
	}
	fmt.Println("listening on http://" + addr)
	srv := &http.Server{Addr: addr, Handler: transport.NewHandler(w.Exchange, w.Data), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
