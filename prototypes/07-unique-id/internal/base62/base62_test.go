package base62

import "testing"

func TestRoundTrip(t *testing.T) {
	for _, n := range []int64{0, 1, 61, 62, 1<<63 - 1} {
		if got, err := Decode(Encode(n)); err != nil || got != n {
			t.Fatal(n, got, err)
		}
	}
	if _, err := Decode("zzzzzzzzzzzz"); err == nil {
		t.Fatal("overflow accepted")
	}
}
