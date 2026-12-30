// Ambassador: a naive app calls a flaky exchange-rate provider.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"time"
)

type Flaky struct {
	calls atomic.Int64
	Dead  atomic.Bool
}

// Every third call succeeds.
func (f *Flaky) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.calls.Add(1)%3 != 0 || f.Dead.Load() {
		http.Error(w, "boom", http.StatusServiceUnavailable)
		return
	}
	fmt.Fprint(w, "USD/INR=85")
}

// naiveApp is all the application code there is.
func naiveApp(base string) string {
	res, err := http.Get(base + "/rate")
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return fmt.Sprintf("%d %s", res.StatusCode, strings.TrimSpace(string(b)))
}

func main() {
	provider := &Flaky{}
	up := httptest.NewServer(provider)
	defer up.Close()
	fmt.Println("WITHOUT ambassador:", naiveApp(up.URL))

	provider.calls.Store(0)
	amb := &Ambassador{Upstream: up.URL, Retries: 2, Backoff: 5 * time.Millisecond,
		Timeout: time.Second, Threshold: 2, Cooldown: 100 * time.Millisecond, Now: time.Now}
	local := httptest.NewServer(amb)
	defer local.Close()
	fmt.Println("WITH ambassador:   ", naiveApp(local.URL), "after", provider.calls.Load(), "upstream attempts")

	provider.Dead.Store(true)
	for i := range 4 {
		provider.calls.Store(0)
		out := naiveApp(local.URL)
		fmt.Printf("provider dead, call %d: %-20s upstream attempts=%d\n", i+1, out, provider.calls.Load())
	}
	provider.Dead.Store(false)
	time.Sleep(120 * time.Millisecond)
	provider.calls.Store(0)
	fmt.Println("after cooldown:    ", naiveApp(local.URL))
}
