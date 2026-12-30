package ratelimit

import (
	"testing"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

var t0 = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) // on a window boundary

func lim(t *testing.T, alg string, limit int, window time.Duration) Limiter {
	t.Helper()
	l, err := New(domain.Spec{Algorithm: alg, Limit: limit, Window: window})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func count(l Limiter, at time.Time, n int) (allowed int) {
	for i := 0; i < n; i++ {
		if l.Allow(at).Allowed {
			allowed++
		}
	}
	return allowed
}

func TestEveryAlgorithmEnforcesTheLimitAndRecovers(t *testing.T) {
	for _, alg := range Algorithms {
		l := lim(t, alg, 10, time.Second)
		want := 10
		if alg == "leaky_bucket" {
			want = 11 // one is forwarded at once, ten more wait in the queue
		}
		if got := count(l, t0, 25); got != want {
			t.Errorf("%s: %d of an instant burst allowed, want %d", alg, got, want)
		}
		d := l.Allow(t0)
		if d.Allowed || d.RetryAfter <= 0 {
			t.Errorf("%s: rejection needs a positive RetryAfter: %+v", alg, d)
		}
		if !l.Allow(t0.Add(d.RetryAfter + time.Millisecond)).Allowed {
			t.Errorf("%s: still rejected after waiting RetryAfter %v", alg, d.RetryAfter)
		}
		if !l.Allow(t0.Add(time.Hour)).Allowed {
			t.Errorf("%s: did not recover", alg)
		}
	}
}

func TestWindowEdge(t *testing.T) {
	want := map[string]int{"fixed_window": 20, "sliding_log": 10, "sliding_counter": 10}
	for alg, n := range want {
		l := lim(t, alg, 10, time.Second)
		got := count(l, t0.Add(950*time.Millisecond), 10) + count(l, t0.Add(1050*time.Millisecond), 10)
		if got != n {
			t.Errorf("%s allowed %d around the boundary, want %d", alg, got, n)
		}
	}
}

// The worked example in Cloudflare's post: 42 requests last minute, 18 so far,
// 15s into this one -> 42*0.75 + 18 = 49.5.
func TestSlidingCounterEstimate(t *testing.T) {
	s := &slidingCounter{limit: 50, window: time.Minute, start: t0, prev: 42, curr: 18}
	if got := s.estimate(t0.Add(15 * time.Second)); got != 49.5 {
		t.Fatalf("estimate %v", got)
	}
}

func TestLeakyBucketSpacesDepartures(t *testing.T) {
	l := lim(t, "leaky_bucket", 10, time.Second)
	for i := 0; i < 5; i++ {
		if d := l.Allow(t0); d.Delay != time.Duration(i)*100*time.Millisecond {
			t.Fatalf("request %d delay %v", i, d.Delay)
		}
	}
}

func TestBadSpec(t *testing.T) {
	for _, s := range []domain.Spec{
		{Algorithm: "nope", Limit: 1, Window: time.Second},
		{Algorithm: "token_bucket", Limit: 0, Window: time.Second},
		{Algorithm: "leaky_bucket", Limit: 1, Window: time.Second, Burst: -1},
	} {
		if _, err := New(s); err == nil {
			t.Errorf("accepted %+v", s)
		}
	}
}

// A long idle period must not save up more than one bucketful.
func TestTokenBucketRefillIsCapped(t *testing.T) {
	l := lim(t, "token_bucket", 10, time.Second)
	count(l, t0, 10)
	if got := count(l, t0.Add(time.Hour), 25); got != 10 {
		t.Fatalf("burst after idling: %d, want 10", got)
	}
}
