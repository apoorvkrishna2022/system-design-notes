package main

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRetryAndBreaker(t *testing.T) {
	p := &Flaky{}
	up := httptest.NewServer(p)
	defer up.Close()
	now := time.Unix(0, 0)
	a := &Ambassador{Upstream: up.URL, Retries: 2, Backoff: time.Millisecond, Timeout: time.Second,
		Threshold: 2, Cooldown: time.Minute, Now: func() time.Time { return now }}
	local := httptest.NewServer(a)
	defer local.Close()
	if got := naiveApp(local.URL); got != "200 USD/INR=85" {
		t.Fatal(got)
	}
	p.Dead.Store(true)
	naiveApp(local.URL)
	naiveApp(local.URL)
	before := p.calls.Load()
	if got := naiveApp(local.URL); got != "503 circuit open" || p.calls.Load() != before {
		t.Fatal(got)
	}
	p.Dead.Store(false)
	now = now.Add(2 * time.Minute)
	if got := naiveApp(local.URL); got != "200 USD/INR=85" {
		t.Fatal(got)
	}
}

// A caller that gives up says nothing about the provider's health, so it must
// not count towards opening the circuit.
func TestCallerCancelDoesNotOpenCircuit(t *testing.T) {
	a := &Ambassador{Upstream: "http://127.0.0.1:1", Timeout: time.Second, Threshold: 1, Cooldown: time.Minute, Now: time.Now}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/", nil))
	if a.open() {
		t.Fatal("circuit opened by a cancelled caller")
	}
}
