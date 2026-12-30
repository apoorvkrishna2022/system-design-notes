package hashslot

import "testing"

func TestCRC16ReferenceValue(t *testing.T) {
	if got := CRC16("123456789"); got != 0x31C3 { // value given in the Redis Cluster spec
		t.Fatalf("%#x", got)
	}
}
