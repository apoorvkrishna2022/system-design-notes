// Request-reply with correlation ID: asking an inventory service over queues.
package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

var stock = map[string]int{"keyboard": 3, "mouse": 14, "monitor": 0, "dock": 7}

// inventory collects `batch` requests and answers them in reverse order, the way
// replicas with different speeds would reorder work.
func inventory(requests <-chan Request, replies chan<- Reply, batch int) {
	var got []Request
	for r := range requests {
		got = append(got, r)
		if len(got) == batch {
			for _, q := range slices.Backward(got) {
				replies <- Reply{q.CorrelationID, q.SKU, stock[q.SKU]}
			}
			got = nil
		}
	}
	close(replies)
}

func main() {
	skus := []string{"keyboard", "mouse", "monitor", "dock"}

	fmt.Println("WITHOUT correlation IDs: assume the next reply is mine")
	req, rep := make(chan Request, 4), make(chan Reply, 4)
	for _, s := range skus {
		req <- Request{SKU: s}
	}
	close(req)
	inventory(req, rep, 4)
	wrong := 0
	for _, s := range skus {
		r := <-rep
		fmt.Printf("  asked %-8s got stock of %-8s = %d\n", s, r.SKU, r.Stock)
		if r.SKU != s {
			wrong++
		}
	}
	fmt.Printf("  %d of %d callers got someone else's answer\n\n", wrong, len(skus))

	fmt.Println("WITH correlation IDs: same reordering, 4 concurrent callers")
	req, rep = make(chan Request), make(chan Reply)
	go inventory(req, rep, 4)
	client, done := NewClient(req, rep)
	results := make([]Reply, len(skus))
	var wg sync.WaitGroup
	for i, s := range skus {
		wg.Go(func() { results[i], _ = client.Call(context.Background(), s) })
	}
	wg.Wait()
	for i, r := range results {
		fmt.Printf("  asked %-8s got stock of %-8s = %d (%s)\n", skus[i], r.SKU, r.Stock, r.CorrelationID)
	}

	fmt.Println("\nTimeout: the service waits for a full batch, the caller does not")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := client.Call(ctx, "mouse")
	fmt.Printf("  err=%v\n", err)
	for _, s := range skus[:3] { // fill the batch so the late reply is sent
		wg.Go(func() { client.Call(context.Background(), s) })
	}
	wg.Wait()
	close(req)
	<-done
	fmt.Printf("  late replies discarded: %d\n", client.Orphans())
}
