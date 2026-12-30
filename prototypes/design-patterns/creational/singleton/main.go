// Command singleton loads application config exactly once per process.
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct{ DSN string }

// loads counts how often the expensive load (file, secrets manager) ran.
var loads atomic.Int32

func load() *Config {
	loads.Add(1)
	time.Sleep(10 * time.Millisecond)
	return &Config{DSN: "postgres://demo"}
}

// Racy is the classic broken version: check, then act. The pointer is atomic,
// so there is no data race, yet the LOGIC still races.
type Racy struct {
	p       atomic.Pointer[Config]
	checked func() // test hook: runs between the check and the act
}

func (r *Racy) Get() *Config {
	if c := r.p.Load(); c != nil {
		return c
	}
	if r.checked != nil {
		r.checked()
	}
	c := load()
	r.p.Store(c)
	return c
}

// Once is sync.Once written by hand (double-checked locking).
type Once struct {
	done atomic.Bool
	mu   sync.Mutex
}

func (o *Once) Do(f func()) {
	if o.done.Load() { // fast path: no lock after initialisation
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.done.Load() { // second check: someone may have won while we waited
		defer o.done.Store(true) // set only AFTER f has finished
		f()
	}
}

// Lazy is a thread-safe singleton holder.
type Lazy struct {
	once Once
	cfg  *Config
}

func (l *Lazy) Get() *Config {
	l.once.Do(func() { l.cfg = load() })
	return l.cfg
}

// shared is the package-level singleton; sync.OnceValue is the idiomatic form.
var shared = sync.OnceValue(load)

// hammer calls get from n goroutines and counts distinct instances seen.
func hammer(n int, get func() *Config) int {
	var mu sync.Mutex
	seen := map[*Config]bool{}
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			c := get()
			mu.Lock()
			seen[c] = true
			mu.Unlock()
		})
	}
	wg.Wait()
	return len(seen)
}

// newRacy makes all n callers pass the nil check before any of them loads,
// so the unlucky interleaving happens every run instead of once a month.
func newRacy(n int) *Racy {
	var gate sync.WaitGroup
	gate.Add(n)
	return &Racy{checked: func() { gate.Done(); gate.Wait() }}
}

func report(label string, get func() *Config) {
	loads.Store(0)
	d := hammer(50, get)
	fmt.Printf("  %-22s 50 callers -> %d loads, %d distinct instances\n", label, loads.Load(), d)
}

func main() {
	fmt.Println("WITHOUT a safe singleton (check-then-act):")
	report("racy", newRacy(50).Get)

	fmt.Println("WITH singleton:")
	report("hand-written Once", new(Lazy).Get)
	report("sync.OnceValue", shared)

	fmt.Println("Pitfall: sync.OnceValues caches the FIRST result, errors included:")
	calls := 0
	connect := sync.OnceValues(func() (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("secrets service timeout")
		}
		return "ok", nil
	})
	for i := range 2 {
		_, err := connect()
		fmt.Printf("  call %d: err=%v (init ran %d time)\n", i+1, err, calls)
	}
	fmt.Println("  -> if init can fail transiently, see ../lazy-initialization")
}
