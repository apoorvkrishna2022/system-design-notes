package filter

import "testing"

func TestFilters(t *testing.T) {
	s := NewSpam()
	if s.Score("claim your free money now") < 0.9 || s.Score("can you review the report") > 0.5 {
		t.Fatal("spam scores wrong")
	}
	sc := NewScanner("abcd", "bce", "zz")
	for in, want := range map[string]string{"xxabcex": "bce", "ababcd": "abcd", "zaz": "", "azz": "zz"} {
		if got := sc.Scan([]byte(in)); got != want {
			t.Fatal(in, got, want)
		}
	}
	l := NewRateLimiter(0, 3)
	if !l.Allow("u", 2) || l.Allow("u", 2) || !l.Allow("u", 1) || !l.Allow("v", 3) {
		t.Fatal("token bucket")
	}
}
