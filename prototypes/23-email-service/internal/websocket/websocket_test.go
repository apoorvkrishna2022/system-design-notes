package websocket

import (
	"bytes"
	"testing"
)

func TestAcceptKeyAndFrames(t *testing.T) {
	// the example from RFC 6455
	if got := AcceptKey("dGhlIHNhbXBsZSBub25jZQ=="); got != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatal(got)
	}
	for _, n := range []int{0, 125, 126, 70000} {
		for _, masked := range []bool{false, true} {
			var buf bytes.Buffer
			data := bytes.Repeat([]byte{'z'}, n)
			WriteFrame(&buf, OpText, data, masked)
			op, got, err := ReadFrame(&buf)
			if err != nil || op != OpText || !bytes.Equal(got, data) {
				t.Fatal(n, masked, err)
			}
		}
	}
}
