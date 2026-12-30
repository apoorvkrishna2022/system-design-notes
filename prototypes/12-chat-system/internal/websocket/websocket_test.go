package websocket

import (
	"bufio"
	"bytes"
	"net"
	"testing"
)

// The example handshake from RFC 6455 section 1.3.
func TestAcceptKeyMatchesRFC(t *testing.T) {
	if got := acceptKey("dGhlIHNhbXBsZSBub25jZQ=="); got != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatal(got)
	}
}

// The masked "Hello" from RFC 6455 section 5.7.
func TestDecodesRFCMaskedHello(t *testing.T) {
	wire := []byte{0x81, 0x85, 0x37, 0xfa, 0x21, 0x3d, 0x7f, 0x9f, 0x4d, 0x51, 0x58}
	f, err := readFrame(bytes.NewReader(wire), 100)
	if err != nil || string(f.payload) != "Hello" || !f.fin || f.opcode != opText {
		t.Fatal(f, err)
	}
}

func TestRoundTripAllLengthEncodings(t *testing.T) {
	for _, n := range []int{0, 125, 126, 65535, 65536} {
		want := bytes.Repeat([]byte("a"), n)
		b, _ := encodeFrame(true, opText, want, true)
		f, err := readFrame(bytes.NewReader(b), n)
		if err != nil || !bytes.Equal(f.payload, want) {
			t.Fatal(n, err)
		}
	}
}

func server(t *testing.T, frames ...[]byte) ([]byte, error) {
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	go func() {
		for _, f := range frames {
			b.Write(f)
		}
	}()
	go func() { // drain pongs and close frames the server sends back
		buf := make([]byte, 100)
		for {
			if _, err := b.Read(buf); err != nil {
				return
			}
		}
	}()
	return (&Conn{raw: a, r: bufio.NewReader(a)}).ReadMessage()
}

func TestFragmentsWithPingInTheMiddle(t *testing.T) {
	one, _ := encodeFrame(false, opText, []byte("Hel"), true)
	ping, _ := encodeFrame(true, opPing, nil, true)
	two, _ := encodeFrame(true, opContinuation, []byte("lo"), true)
	got, err := server(t, one, ping, two)
	if err != nil || string(got) != "Hello" {
		t.Fatal(string(got), err)
	}
}

func TestRejectsProtocolViolations(t *testing.T) {
	unmasked, _ := encodeFrame(true, opText, []byte("x"), false)
	badUTF8, _ := encodeFrame(true, opText, []byte{0xff}, true)
	huge := []byte{0x81, 0xff, 0x7f, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	for name, f := range map[string][]byte{"unmasked": unmasked, "utf8": badUTF8, "huge": huge} {
		if _, err := server(t, f); err == nil {
			t.Error("accepted", name)
		}
	}
}
