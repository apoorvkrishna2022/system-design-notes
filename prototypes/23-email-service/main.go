// Command 23-email-service is a teaching prototype of a Gmail-like mail service
// (chapter 23). See README.md. This file only wires the layers together:
// repositories -> services -> handlers, for two mail domains in one process.
package main

import (
	"crypto/ed25519"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/23-email-service/internal/demo"
	"prototypes/23-email-service/internal/dns"
	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/pubsub"
	"prototypes/23-email-service/internal/queue"
	"prototypes/23-email-service/internal/repository"
	"prototypes/23-email-service/internal/service"
	"prototypes/23-email-service/internal/smtp"
	"prototypes/23-email-service/internal/transport"
)

var retryPolicy = queue.Policy{Base: 50 * time.Millisecond, Max: 400 * time.Millisecond, MaxAttempts: 10}

func main() {
	serve := flag.Bool("serve", false, "start the HTTP API instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8023", "listen address for -serve")
	flag.Parse()
	dir, err := os.MkdirTemp("", "mail-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	world, stop, err := build(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer stop()
	if !*serve {
		if err := demo.Run(world); err != nil {
			log.Fatal(err)
		}
		return
	}
	log.Printf("webmail on http://%s  (SMTP: alpha.test %s, beta.test %s)", *addr, world.Alpha.SMTP.Addr(), world.Beta.SMTP.Addr())
	log.Fatal((&http.Server{Addr: *addr, Handler: world.Handler, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

func build(dir string) (*demo.World, func(), error) {
	names := dns.New()
	var stops []func()
	stop := func() {
		for i := len(stops) - 1; i >= 0; i-- {
			stops[i]()
		}
	}
	tenants := map[string]transport.Tenant{}
	node := func(name string, users ...string) (*demo.Node, error) {
		root := filepath.Join(dir, name)
		mail, err := repository.OpenMailStore(filepath.Join(root, "meta"), 3)
		if err != nil {
			return nil, err
		}
		stops = append(stops, mail.Close)
		blobs, err := repository.OpenFileBlobs(filepath.Join(root, "blobs"))
		if err != nil {
			return nil, err
		}
		index, err := repository.OpenInvertedIndex(filepath.Join(root, "search"))
		if err != nil {
			return nil, err
		}
		stops = append(stops, index.Close)
		indexer := service.StartIndexer(index)
		stops = append(stops, indexer.Close)
		outbox, err := queue.Open[domain.Outbound](filepath.Join(root, "outgoing.journal"), retryPolicy)
		if err != nil {
			return nil, err
		}
		public, private, err := ed25519.GenerateKey(nil)
		if err != nil {
			return nil, err
		}
		hub, client := pubsub.NewHub(), &smtp.Client{}
		svc := service.New(service.Deps{Domain: name, Users: users, Mail: mail, Blobs: blobs, Search: indexer,
			Events: hub, Outbox: outbox, SMTP: client, DNS: names, SignKey: private, MaxAttempts: retryPolicy.MaxAttempts})
		server, err := smtp.Listen("127.0.0.1:0", svc)
		if err != nil {
			return nil, err
		}
		names.Publish(name, server.Addr(), public)
		n := &demo.Node{Mail: svc, Store: mail, Blobs: blobs, Index: index, Queue: outbox, SMTP: server, Client: client}
		stops = append(stops, func() { n.SMTP.Close() })
		outbox.Start(2, func(it queue.Item[domain.Outbound]) error { return svc.Deliver(it.Payload, it.Attempts) })
		stops = append(stops, outbox.Close)
		tenants[name] = transport.Tenant{Mail: svc, Hub: hub}
		return n, nil
	}
	alpha, err := node("alpha.test", "alice", "carol")
	if err != nil {
		return nil, stop, err
	}
	beta, err := node("beta.test", "bob", "dan")
	if err != nil {
		return nil, stop, err
	}
	return &demo.World{Dir: dir, Alpha: alpha, Beta: beta, Handler: transport.NewHandler(tenants), Policy: retryPolicy}, stop, nil
}
