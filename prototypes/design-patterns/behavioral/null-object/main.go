// Null Object: optional cache and metrics without nil checks.
package main

import "fmt"

// WITHOUT: optional dependencies are nil, and every use needs a guard.
type naiveService struct {
	db      map[string]string
	metrics *atomicCounter // optional
}
type atomicCounter struct{ n int }

func (s *naiveService) lookup(code string) (url string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("PANIC: %v", r)
		}
	}()
	url, ok := s.db[code]
	if ok && s.metrics != nil {
		s.metrics.n++
	}
	if !ok {
		s.metrics.n++ // the rarely-run path forgot the guard
	}
	return url, nil
}

func main() {
	db := map[string]string{"abc": "https://example.com/a"}
	fmt.Println("== WITHOUT: nil checks ==")
	n := &naiveService{db: db}
	for _, code := range []string{"abc", "zzz"} {
		url, err := n.lookup(code)
		fmt.Printf("%s -> %q %v\n", code, url, err)
	}

	fmt.Println("\n== WITH: null objects ==")
	counts := Counter{}
	for _, c := range []struct {
		name string
		s    *Service
	}{
		{"bare", New(db)},
		{"instrumented", New(db, WithCache(MapCache{}), WithMetrics(counts))},
	} {
		for _, code := range []string{"abc", "abc", "zzz"} {
			url, err := c.s.Lookup(code)
			fmt.Printf("%-12s %s -> %q err=%v\n", c.name, code, url, err)
		}
	}
	fmt.Println("metrics:", counts)

	fmt.Println("\n== Go trap: a nil pointer inside an interface is not nil ==")
	var p *MapCache
	var c Cache = p
	fmt.Println("p == nil:", p == nil, "| c == nil:", c == nil)
}
