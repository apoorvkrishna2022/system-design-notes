package demo

import (
	"time"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/transport"
)

// Batching is the main throughput lever: one request, one syscall and one CRC
// pass cover many messages. The price is latency, because the first message of
// a batch waits for the batch to fill (or for the "linger" timer).

type batchResult struct {
	Size       int
	PerSecond  float64       // messages per second when sent flat out
	AvgLatency time.Duration // at a steady trickle: wait to fill + send
}

// measureBatching sends over a real loopback TCP connection.
func measureBatching(cl *transport.Client, topic string, size, total int) (batchResult, error) {
	msg := domain.Msg{Key: "k", Value: make([]byte, 100)}
	batch := make([]domain.Msg, size)
	for i := range batch {
		batch[i] = msg
	}
	start := time.Now()
	for sent := 0; sent < total; sent += size {
		if _, err := cl.Produce(topic, 0, batch[:min(size, total-sent)], domain.AcksLeader); err != nil {
			return batchResult{}, err
		}
	}
	res := batchResult{Size: size, PerSecond: float64(total) / time.Since(start).Seconds()}

	// Latency: messages arrive one every 200µs and leave when the batch is full.
	var waiting []time.Time
	var sum time.Duration
	var n int
	next := time.Now()
	for range 200 {
		for time.Now().Before(next) {
		}
		next = next.Add(200 * time.Microsecond)
		waiting = append(waiting, time.Now())
		if len(waiting) == size {
			if _, err := cl.Produce(topic, 0, batch, domain.AcksLeader); err != nil {
				return res, err
			}
			done := time.Now()
			for _, t := range waiting {
				sum += done.Sub(t)
				n++
			}
			waiting = waiting[:0]
		}
	}
	if n > 0 {
		res.AvgLatency = sum / time.Duration(n)
	}
	return res, nil
}
