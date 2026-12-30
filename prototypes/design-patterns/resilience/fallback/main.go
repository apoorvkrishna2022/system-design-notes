// Command fallback serves a shop's home-page recommendations when the
// personalisation service is down.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type recommender struct {
	mu       sync.Mutex
	down     bool
	lastGood map[string][]string // stands in for a cache such as Redis
}

var errDown = errors.New("personalisation service unavailable")

func (r *recommender) live(user string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.down {
		return nil, errDown
	}
	v := []string{"running shoes", "gps watch"}
	r.lastGood[user] = v
	return v, nil
}

func (r *recommender) cached(user string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.lastGood[user]; ok {
		return v, nil
	}
	return nil, errors.New("no cached entry")
}

func (r *recommender) sources(user string) []Source[[]string] {
	return []Source[[]string]{
		{"live", func(context.Context) ([]string, error) { return r.live(user) }},
		{"last-good cache", func(context.Context) ([]string, error) { return r.cached(user) }},
		{"static bestsellers", func(context.Context) ([]string, error) { return []string{"gift card", "socks"}, nil }},
	}
}

func show(r *recommender, user string) {
	res, err := First(context.Background(), r.sources(user)...)
	fmt.Printf("  %-5s %v from=%q degraded=%v err=%v\n", user, res.Value, res.From, res.Degraded, err)
}

func main() {
	r := &recommender{lastGood: map[string][]string{}}
	fmt.Println("== healthy ==")
	show(r, "alice")
	r.down = true
	fmt.Println("\n== service down, WITHOUT fallback: the page errors ==")
	_, err := r.live("alice")
	fmt.Println("  alice error:", err)
	fmt.Println("\n== service down, WITH fallback ==")
	show(r, "alice") // has a cached answer
	show(r, "bob")   // never seen
}
