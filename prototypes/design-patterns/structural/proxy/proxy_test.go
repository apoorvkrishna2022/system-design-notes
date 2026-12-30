package main

import (
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

func TestLazyOpensOnceAndRetriesFailures(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	p := &lazy{open: func() (Reports, error) {
		mu.Lock()
		defer mu.Unlock()
		if calls++; calls == 1 {
			return nil, errors.New("boot failure")
		}
		return &warehouse{data: map[string]string{"a": "1"}}, nil
	}}
	if _, err := p.Fetch("u", "a"); err == nil {
		t.Fatal("want first open to fail")
	}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if v, err := p.Fetch("u", "a"); err != nil || v != "1" {
				t.Error(v, err)
			}
		})
	}
	wg.Wait()
	if calls != 2 {
		t.Fatalf("opens=%d want 2", calls)
	}
}

func TestRemoteKeepsTheContract(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	local := guard{next: &lazy{open: openWarehouse}, restricted: map[string]string{"payroll": "cfo"}}
	go serve(l, local)
	r := remote{addr: l.Addr().String(), timeout: time.Second}
	for _, c := range []struct{ user, id string }{{"cfo", "payroll"}, {"x", "payroll"}, {"x", "nope"}, {"x", "sales"}} {
		wantBody, wantErr := local.Fetch(c.user, c.id)
		body, err := r.Fetch(c.user, c.id)
		if body != wantBody || (wantErr == nil) != (err == nil) {
			t.Errorf("%v: local=%q,%v remote=%q,%v", c, wantBody, wantErr, body, err)
		}
		for _, sentinel := range []error{ErrForbidden, ErrNotFound} {
			if errors.Is(wantErr, sentinel) != errors.Is(err, sentinel) {
				t.Errorf("%v: error identity lost: %v vs %v", c, wantErr, err)
			}
		}
	}
	if _, err := r.Fetch("a b", "sales"); err == nil {
		t.Error("spaces must be rejected, not injected into the protocol")
	}
}
