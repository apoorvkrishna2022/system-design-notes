package repository

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/kvstore"
)

func hammer(t *testing.T, repo func(*kvstore.Client) CounterRepository) int64 {
	t.Helper()
	srv, err := kvstore.Start("127.0.0.1:0", time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for g := 0; g < 3; g++ {
		r := repo(kvstore.NewClient(srv.Addr()))
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ok, err := r.Allow("k", 25)
				if err != nil {
					t.Error(err)
				}
				if ok {
					allowed.Add(1)
				}
			}()
		}
	}
	wg.Wait()
	return allowed.Load()
}

func TestAtomicStrategiesNeverOverAdmit(t *testing.T) {
	for name, repo := range map[string]func(*kvstore.Client) CounterRepository{
		"locked": func(c *kvstore.Client) CounterRepository { return Locked{c} },
		"incr":   func(c *kvstore.Client) CounterRepository { return Incr{c} },
		"script": func(c *kvstore.Client) CounterRepository { return Script{c} },
	} {
		if got := hammer(t, repo); got != 25 {
			t.Errorf("%s allowed %d, want 25", name, got)
		}
	}
}

func TestRemoteTakeSharesOneLimit(t *testing.T) {
	srv, err := kvstore.Start("127.0.0.1:0", 0)
	if err != nil {
		t.Fatal(err)
	}
	a, b := &Remote{kvstore.NewClient(srv.Addr())}, &Remote{kvstore.NewClient(srv.Addr())}
	spec := domain.Spec{Algorithm: "sliding_log", Limit: 3, Window: time.Hour}
	allowed := 0
	for i := 0; i < 10; i++ {
		d, err := []*Remote{a, b}[i%2].Take("k", spec)
		if err != nil {
			t.Fatal(err)
		}
		if d.Allowed {
			allowed++
		}
	}
	if allowed != 3 {
		t.Fatalf("allowed %d", allowed)
	}
	srv.Close()
	if _, err := a.Take("k", spec); err == nil {
		t.Fatal("expected an error once the store is gone")
	}
}

func TestBadRulesDoNotReplaceGoodOnes(t *testing.T) {
	r, err := NewRules([]byte(DefaultRules))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{`, `{"rulez":[]}`,
		`{"rules":[{"name":"x","key":"ip","algorithm":"token_bucket","limit":0,"window":"1s"}]}`} {
		if _, err := r.Save([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	if len(r.Config().Rules) != 4 {
		t.Fatal("good rules were lost")
	}
}
