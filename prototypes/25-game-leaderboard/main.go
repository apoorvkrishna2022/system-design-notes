// PodiumDB is a teaching prototype of a real-time leaderboard (chapter 25).
// This file only wires things together.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"prototypes/25-game-leaderboard/internal/demo"
	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/repository"
	"prototypes/25-game-leaderboard/internal/service"
	"prototypes/25-game-leaderboard/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8025", "listen address")
	n := flag.Int("n", 300000, "players in the demo")
	data := flag.String("data", filepath.Join(os.TempDir(), "podium-wins.jsonl"), "wins log used by -serve")
	sign := flag.String("sign", "", "print the signature for \"match,user,points\" and exit")
	flag.Parse()

	if *sign != "" {
		w, err := parseWin(*sign)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(service.Sign([]byte(demo.Secret), w))
		return
	}
	if !*serve {
		if err := demo.Run(os.Stdout, max(*n, 20000)); err != nil {
			log.Fatal(err)
		}
		return
	}
	wins, err := repository.OpenWins(*data)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.New(wins, repository.GeneratedUsers{},
		func() repository.Leaderboard { return repository.NewSortedSet() }, []byte(demo.Secret))
	log.Printf("replayed %d wins from %s", svc.Rebuild(), *data)
	log.Printf("PodiumDB on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(svc, func() string { return demo.Month })))
}

func parseWin(s string) (domain.Win, error) {
	w := domain.Win{Month: demo.Month}
	parts := strings.Split(s, ",")
	if len(parts) != 3 {
		return w, domain.ErrBadRequest
	}
	w.MatchID, w.User = parts[0], parts[1]
	_, err := fmt.Sscan(parts[2], &w.Points)
	return w, err
}
