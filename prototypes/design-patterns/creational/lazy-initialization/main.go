// Command lazy-initialization builds one client per tenant, on first use.
// A keyed one-instance-per-key holder like this is also called a multiton.
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Client struct{ Tenant string }

type entry struct {
	ready chan struct{} // closed when val/err are final
	val   *Client
	err   error
}

// Multiton creates at most one Client per key. Callers of the same key share
// one in-flight construction; different keys do not block each other.
type Multiton struct {
	mu   sync.Mutex
	m    map[string]*entry
	open func(string) (*Client, error)
}

func NewMultiton(open func(string) (*Client, error)) *Multiton {
	return &Multiton{m: map[string]*entry{}, open: open}
}

func (t *Multiton) Get(key string) (*Client, error) {
	t.mu.Lock()
	e, ok := t.m[key]
	if !ok {
		e = &entry{ready: make(chan struct{})}
		t.m[key] = e
	}
	t.mu.Unlock()
	if ok {
		<-e.ready // someone else is (or was) building it
		return e.val, e.err
	}
	e.err = errors.New("open panicked") // overwritten unless open panics
	defer func() {                      // deferred: waiters must always be released
		if e.err != nil {
			t.mu.Lock()
			delete(t.m, key) // do not cache failures: the next caller retries
			t.mu.Unlock()
		}
		close(e.ready)
	}()
	e.val, e.err = t.open(key) // outside the lock
	return e.val, e.err
}

// slowOpen stands for DNS + TLS + auth against a tenant database.
func slowOpen(opens *atomic.Int32) func(string) (*Client, error) {
	var failed atomic.Bool
	return func(tenant string) (*Client, error) {
		opens.Add(1)
		time.Sleep(5 * time.Millisecond)
		if tenant == "flaky" && failed.CompareAndSwap(false, true) {
			return nil, errors.New("flaky: connection refused")
		}
		return &Client{tenant}, nil
	}
}

func main() {
	fmt.Println("WITHOUT laziness (open all 200 tenants at startup):")
	var opens atomic.Int32
	open := slowOpen(&opens)
	start := time.Now()
	for i := range 200 {
		open(fmt.Sprint("tenant-", i))
	}
	fmt.Printf("  startup took %v, %d clients opened\n", time.Since(start).Round(100*time.Millisecond), opens.Load())

	fmt.Println("WITH lazy initialisation:")
	opens.Store(0)
	start = time.Now()
	m := NewMultiton(slowOpen(&opens))
	var wg sync.WaitGroup
	for i := range 300 {
		wg.Go(func() { m.Get([]string{"acme", "globex", "initech"}[i%3]) })
	}
	wg.Wait()
	fmt.Printf("  300 requests for 3 tenants: %d opens in %v\n", opens.Load(), time.Since(start).Round(time.Millisecond))

	_, err := m.Get("flaky")
	fmt.Println("  first call: ", err)
	c, err := m.Get("flaky")
	fmt.Printf("  second call: client for %q, err=%v (the failure was not cached)\n", c.Tenant, err)
	fmt.Println("  cost of laziness: the first request of each tenant pays the latency")
}
