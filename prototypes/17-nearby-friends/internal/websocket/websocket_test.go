package websocket

import "testing"

func TestAcceptKeyRFCExample(t *testing.T) {
	if k := acceptKey("dGhlIHNhbXBsZSBub25jZQ=="); k != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatal(k)
	}
}
