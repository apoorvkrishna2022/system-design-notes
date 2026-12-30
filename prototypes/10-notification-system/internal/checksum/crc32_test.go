package checksum

import "testing"

func TestKnownValue(t *testing.T) {
	if got := CRC32([]byte("123456789")); got != 0xCBF43926 {
		t.Fatalf("crc32 = %x", got)
	}
}
