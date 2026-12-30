package hashfn

import "testing"

func TestCRC32KnownValue(t *testing.T) {
	if got := CRC32([]byte("123456789")); got != 0xCBF43926 {
		t.Fatalf("CRC32 check value = %#x", got)
	}
}
