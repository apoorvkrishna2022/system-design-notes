// Command 12-chat-system is a teaching chat system (chapter 12). This file only
// wires things together.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/12-chat-system/internal/demo"
	"prototypes/12-chat-system/internal/repository"
	"prototypes/12-chat-system/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the web chat instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8012", "listen address of the API server and web page")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	path := filepath.Join(os.TempDir(), "chat-prototype-messages.log")
	history, err := repository.OpenFileMessages(path)
	if err != nil {
		log.Fatal(err)
	}
	key := make([]byte, 32)
	rand.Read(key)
	timing := demo.Timing{Heartbeat: 2 * time.Second, Timeout: 6 * time.Second, Lease: 2 * time.Second}
	cluster, err := demo.NewCluster(3, timing, history, key)
	if err != nil {
		log.Fatal(err)
	}
	cluster.Pushes.Print = func(line string) { log.Println(line) }
	fmt.Printf("open http://%s  (users ann, bob, cat)\nhistory file: %s\n", *addr, path)
	log.Fatal(http.ListenAndServe(*addr, transport.API(cluster.Chat, cluster.Registry, cluster.Tokens, cluster.Kill)))
}
