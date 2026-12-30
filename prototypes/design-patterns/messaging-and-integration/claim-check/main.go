// Claim check: a scanned invoice is too big to put on the message bus.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

const maxMessage = 256 * 1024

var ErrTooLarge = errors.New("message exceeds broker limit")

// Bus is a broker with a size limit that counts the bytes it carries.
type Bus struct {
	queues map[string][][]byte
	bytes  int
}

func NewBus() *Bus { return &Bus{queues: map[string][][]byte{}} }

// Publish copies the message once per consumer queue.
func (b *Bus) Publish(msg []byte, consumers ...string) error {
	if len(msg) > maxMessage {
		return fmt.Errorf("%w: %d bytes", ErrTooLarge, len(msg))
	}
	for _, c := range consumers {
		b.queues[c] = append(b.queues[c], msg)
		b.bytes += len(msg)
	}
	return nil
}

// Send stores the payload first and only then publishes the ticket, so a
// consumer can never receive a claim for data that is not there yet.
func Send(bus *Bus, store BlobStore, payload []byte, consumers ...string) error {
	claim, err := store.Put(payload, len(consumers))
	if err != nil {
		return err
	}
	msg, err := json.Marshal(claim)
	if err != nil {
		return err
	}
	return bus.Publish(msg, consumers...)
}

// Receive redeems the next ticket in a consumer's queue.
func Receive(bus *Bus, store BlobStore, consumer string) ([]byte, error) {
	q := bus.queues[consumer]
	if len(q) == 0 {
		return nil, errors.New("queue empty")
	}
	bus.queues[consumer] = q[1:]
	var c Claim
	if err := json.Unmarshal(q[0], &c); err != nil {
		return nil, err
	}
	data, err := store.Get(c)
	if err != nil {
		return nil, err
	}
	store.Release(c.Key)
	return data, nil
}

func main() {
	scan := bytes.Repeat([]byte("invoice-pixels "), 200_000) // about 3 MB
	consumers := []string{"ocr", "archive", "fraud"}

	fmt.Println("WITHOUT claim check")
	bus := NewBus()
	fmt.Printf("  publish %d bytes: %v\n\n", len(scan), bus.Publish(scan, consumers...))

	fmt.Println("WITH claim check")
	store := NewMemoryStore()
	if err := Send(bus, store, scan, consumers...); err != nil {
		panic(err)
	}
	fmt.Printf("  ticket on the bus: %s\n", bus.queues["ocr"][0])
	fmt.Printf("  bus carried %d bytes for 3 consumers; blobs stored: %d\n", bus.bytes, store.Len())
	for _, c := range consumers {
		data, err := Receive(bus, store, c)
		fmt.Printf("  %-7s got %d bytes (intact=%v, err=%v); blobs left: %d\n",
			c, len(data), bytes.Equal(data, scan), err, store.Len())
	}
}
