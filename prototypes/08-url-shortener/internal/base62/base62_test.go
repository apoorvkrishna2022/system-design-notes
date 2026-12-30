package base62

import "testing"

func TestRoundTrip(t *testing.T) {
	for _, n := range []uint64{0, 61, 62, 2009215674938, Space7 - 1, ^uint64(0)} {
		got, err := Decode(Encode(n))
		if err != nil || got != n {
			t.Fatalf("round trip %d: %d %v", n, got, err)
		}
	}
	if Encode(2009215674938) != "zn9edcu" {
		t.Fatal("chapter example mismatch")
	}
}

func TestScrambleIsInjective(t *testing.T) {
	seen := map[uint64]bool{}
	for i := uint64(0); i < 100000; i++ {
		v := Scramble(i)
		if v >= Space7 || seen[v] {
			t.Fatalf("collision at %d", i)
		}
		seen[v] = true
	}
}
