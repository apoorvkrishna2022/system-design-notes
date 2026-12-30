package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestRoundTripAndCleanup(t *testing.T) {
	bus, store := NewBus(), NewMemoryStore()
	payload := bytes.Repeat([]byte("x"), maxMessage*3)
	if err := bus.Publish(payload, "a"); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
	if err := Send(bus, store, payload, "a", "b"); err != nil {
		t.Fatal(err)
	}
	for i, c := range []string{"a", "b"} {
		got, err := Receive(bus, store, c)
		if err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("%s: %v", c, err)
		}
		if want := 1 - i; store.Len() != want {
			t.Fatalf("blobs=%d want %d", store.Len(), want)
		}
	}
}

func TestTamperedBlobIsDetected(t *testing.T) {
	store := NewMemoryStore()
	c, _ := store.Put([]byte("original"), 1)
	store.blobs[c.Key].data = []byte("replaced")
	if _, err := store.Get(c); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("got %v", err)
	}
	store.Release(c.Key)
	if _, err := store.Get(c); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}
