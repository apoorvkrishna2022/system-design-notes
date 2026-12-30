// Command 10-notification-system is a teaching notification service (chapter
// 10). This file only wires things together.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/10-notification-system/internal/demo"
	"prototypes/10-notification-system/internal/domain"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/service"
	"prototypes/10-notification-system/internal/transport"
)

const (
	demoAppKey    = "demo-app"
	demoAppSecret = "demo-secret-not-for-production"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8010", "listen address for -serve")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	path := filepath.Join(os.TempDir(), "notification-prototype.log")
	fileLog, err := repository.OpenFileLog(path)
	if err != nil {
		log.Fatal(err)
	}
	fakes := provider.Set(0.2, 0.02)
	svc, rec := service.New(demo.Options(demo.SeedUsers(5), fileLog, fakes))
	svc.Delivery.Start()
	outages := map[domain.Channel]transport.Outage{}
	for ch, f := range fakes {
		outages[ch] = f
	}
	auth := &transport.Auth{Secrets: map[string]string{demoAppKey: demoAppSecret}, Now: time.Now}
	fmt.Printf("listening on http://%s  (users u0..u4, app key %q)\nnotification log: %s (%d pending recovered)\n",
		*addr, demoAppKey, path, len(rec.Pending))
	log.Fatal(http.ListenAndServe(*addr, transport.Handler(svc, auth, outages)))
}
