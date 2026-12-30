// Command 04-rate-limiter is an API gateway rate limiter built from scratch
// (chapter 4). This file only wires things together; see README.md.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"prototypes/04-rate-limiter/internal/demo"
	"prototypes/04-rate-limiter/internal/kvstore"
	"prototypes/04-rate-limiter/internal/repository"
	"prototypes/04-rate-limiter/internal/service"
	"prototypes/04-rate-limiter/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the gateway instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8004", "listen address for -serve")
	rules := flag.String("rules", "", "JSON rule file for -serve (default: built-in rules)")
	flag.Parse()
	var err error
	if *serve {
		err = runServer(*addr, *rules)
	} else {
		err = demo.Run(os.Stdout)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// runServer wires repositories -> service -> handler.
func runServer(addr, rulesFile string) error {
	raw := []byte(repository.DefaultRules)
	if rulesFile != "" {
		b, err := os.ReadFile(rulesFile)
		if err != nil {
			return err
		}
		raw = b
	}
	rules, err := repository.NewRules(raw)
	if err != nil {
		return err
	}
	store, err := kvstore.Start("127.0.0.1:0", time.Millisecond)
	if err != nil {
		return err
	}
	defer store.Close()
	limits := &repository.Remote{Client: kvstore.NewClient(store.Addr())}
	gateway := &transport.Gateway{Service: service.New(limits, rules), Next: http.HandlerFunc(transport.Backend)}
	fmt.Printf("gateway on http://%s (counter store on %s)\n", addr, store.Addr())
	server := &http.Server{Addr: addr, Handler: transport.NewMux(gateway), ReadHeaderTimeout: 5 * time.Second}
	return server.ListenAndServe()
}
