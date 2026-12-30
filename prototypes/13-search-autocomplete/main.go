// Command 13-search-autocomplete is a teaching typeahead service (chapter 13).
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/13-search-autocomplete/internal/demo"
	"prototypes/13-search-autocomplete/internal/repository"
	"prototypes/13-search-autocomplete/internal/service"
	"prototypes/13-search-autocomplete/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8013", "listen address for -serve")
	dir := flag.String("data", filepath.Join(os.TempDir(), "autocomplete-data"), "data directory for -serve")
	every := flag.Duration("rebuild", time.Minute, "how often the worker rebuilds the trie")
	flag.Parse()
	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *every <= 0 {
		log.Fatal("-rebuild must be positive")
	}

	// Repositories.
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		log.Fatal(err)
	}
	queryLog, err := repository.OpenFileLog(filepath.Join(*dir, "queries.log"))
	if err != nil {
		log.Fatal(err)
	}
	trieDB := repository.TrieFile(filepath.Join(*dir, "trie.bin"))

	// Services.
	collector := &service.Collector{Log: queryLog}
	suggester := &service.Suggester{Filter: &service.Filter{}}
	if queryLog.Size() == 0 {
		if err := demo.Generate(collector, 100000, time.Now(), 1); err != nil {
			log.Fatal(err)
		}
	}
	rebuild := func() (int, error) {
		items, err := service.Aggregate(queryLog, time.Now(), 7*24*time.Hour, 0.5)
		if err != nil {
			return 0, err
		}
		_, err = suggester.Rebuild(items, trieDB)
		return len(items), err
	}
	// Serve the last saved trie at once if there is one, else build now.
	if items, err := trieDB.Load(); err == nil {
		suggester.Publish(items)
	} else if _, err := rebuild(); err != nil {
		log.Fatal(err)
	}
	go func() { // the worker; the log is flushed by each rebuild's scan
		for range time.Tick(*every) {
			if _, err := rebuild(); err != nil {
				log.Print("rebuild failed, still serving the old trie: ", err)
			}
		}
	}()

	// Transport.
	handler := transport.NewHandler(transport.Deps{
		Suggest: suggester.Suggest, Record: collector.Record,
		Rebuild: rebuild, Block: suggester.Filter.Block,
	})
	fmt.Printf("open http://%s (data in %s)\n", *addr, *dir)
	srv := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
