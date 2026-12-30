// Command graceful-shutdown: deploying a checkout service without losing orders.
// Pass -wait to keep it running until Ctrl-C.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// traffic starts n requests and returns once all are being handled.
func traffic(a *App, n int) (paid *atomic.Int64, wg *sync.WaitGroup) {
	paid, wg = new(atomic.Int64), new(sync.WaitGroup)
	client := &http.Client{Timeout: 3 * time.Second}
	for i := range n {
		wg.Go(func() {
			resp, err := client.Get(fmt.Sprintf("%s/order/%d", a.URL, i))
			if err != nil {
				return
			}
			defer resp.Body.Close()
			if b, _ := io.ReadAll(resp.Body); string(b) == "paid" {
				paid.Add(1)
			}
		})
	}
	for range n {
		<-a.Started
	}
	return paid, wg
}

func must(a *App, err error) *App {
	if err != nil {
		panic(err)
	}
	return a
}

func main() {
	wait := flag.Bool("wait", false, "serve until SIGINT/SIGTERM")
	flag.Parse()
	if *wait {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		a := must(StartApp())
		fmt.Println("try: curl", a.URL+"/order/1", " then press Ctrl-C")
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		fmt.Println("shutdown:", a.Shutdown(shut))
		return
	}

	a := must(StartApp())
	paid, wg := traffic(a, 20)
	a.Kill()
	wg.Wait()
	fmt.Printf("WITHOUT: killed with 20 in flight   -> %d customers got a response, %d receipts sent\n", paid.Load(), a.Sent.Load())

	a = must(StartApp())
	paid, wg = traffic(a, 20)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := a.Shutdown(ctx)
	wg.Wait()
	fmt.Printf("WITH:    graceful shutdown          -> %d customers got a response, %d receipts sent, err=%v\n", paid.Load(), a.Sent.Load(), err)

	a = must(StartApp())
	_, wg = traffic(a, 5)
	short, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()
	err = a.Shutdown(short)
	wg.Wait()
	fmt.Println("Deadline too short (10ms for 100ms requests):", err)
}
