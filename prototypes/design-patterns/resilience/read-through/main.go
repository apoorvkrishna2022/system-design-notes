// Command read-through resolves short links.
package main

import (
	"fmt"
	"time"
)

func store(reads *int) func(string) (string, error) {
	links := map[string]string{"go": "https://go.dev"}
	return func(k string) (string, error) {
		*reads++
		if v, ok := links[k]; ok {
			return v, nil
		}
		return "", ErrNotFound
	}
}

func hammer(get func(string) (string, error)) {
	for range 500 {
		_, _ = get("go")
		_, _ = get("nope") // a bot probing links that do not exist
	}
}

func main() {
	for _, c := range []struct {
		name   string
		negTTL time.Duration
		cached bool
	}{
		{"WITHOUT a cache", 0, false},
		{"WITH read-through, misses not cached", 0, true},
		{"WITH read-through + negative caching", time.Second, true},
	} {
		reads := 0
		get := store(&reads)
		if c.cached {
			get = New(get, time.Minute, c.negTTL).Get
		}
		hammer(get)
		fmt.Printf("== %s ==\n  1000 lookups -> database reads: %d\n", c.name, reads)
	}
}
