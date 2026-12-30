package checksum

import "testing"

func TestKnownValue(t *testing.T) {
	// Standard check value for CRC-32C.
	if got := CRC32C([]byte("123456789")); got != 0xe3069283 {
		t.Fatalf("crc32c = %#x", got)
	}
}
