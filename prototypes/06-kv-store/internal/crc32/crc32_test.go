package crc32

import "testing"

func TestKnownValue(t *testing.T) {
	if got := Checksum([]byte("123456789")); got != 0xCBF43926 {
		t.Fatalf("%#x", got)
	}
}
