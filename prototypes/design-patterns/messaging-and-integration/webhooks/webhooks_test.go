package main

import (
	"errors"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	body := []byte(`{"a":1}`)
	sig := Sign(body, now, "k1", "k2")
	cases := []struct {
		header, secret string
		body           []byte
		at             time.Time
		want           error
	}{
		{sig, "k1", body, now, nil},
		{sig, "k2", body, now, nil},
		{sig, "k3", body, now, ErrBadSignature},
		{sig, "k1", []byte(`{"a":2}`), now, ErrBadSignature},
		{sig, "k1", body, now.Add(time.Hour), ErrStale},
		{sig, "k1", body, now.Add(-time.Hour), ErrStale},
		{"", "k1", body, now, ErrBadHeader},
		{"t=1,v1=zz", "k1", body, now, ErrBadHeader},
	}
	for i, c := range cases {
		if err := Verify(c.header, c.body, c.secret, c.at, 5*time.Minute); !errors.Is(err, c.want) {
			t.Errorf("case %d: got %v want %v", i, err, c.want)
		}
	}
}

func TestConcurrentDuplicatesCreditOnce(t *testing.T) {
	rc := &Receiver{Secret: "s", Now: time.Now}
	srv := httptest.NewServer(rc)
	defer srv.Close()
	body := []byte(`{"id":"e","amount":5}`)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { post(srv.URL, Sign(body, time.Now(), "s"), body) })
	}
	wg.Wait()
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.Credited != 5 {
		t.Fatalf("credited %d", rc.Credited)
	}
}

func TestSenderBacksOffThenGivesUp(t *testing.T) {
	rc := &Receiver{Secret: "s", Now: time.Now, outage: 100}
	srv := httptest.NewServer(rc)
	defer srv.Close()
	var waits []time.Duration
	s := &Sender{Secret: "s", Base: time.Second, Attempts: 4, Jitter: func() float64 { return 0 },
		Sleep: func(d time.Duration) { waits = append(waits, d) }, Log: func(string) {}}
	if err := s.Deliver(srv.URL, Event{ID: "e"}); err == nil {
		t.Fatal("want error")
	}
	if len(waits) != 3 || waits[1] != 2*waits[0] || waits[2] != 2*waits[1] {
		t.Fatalf("waits=%v", waits)
	}
}
