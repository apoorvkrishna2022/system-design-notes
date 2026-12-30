package checksum

import "testing"

func TestKnownValue(t *testing.T) {
	// The standard check value of CRC-32/IEEE.
	if got := CRC32([]byte("123456789")); got != 0xCBF43926 {
		t.Fatalf("got %#x", got)
	}
}
