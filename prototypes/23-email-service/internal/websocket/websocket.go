// Package websocket is RFC 6455 by hand. It starts as an HTTP request asking to
// "Upgrade"; after a 101 reply the same TCP connection carries small frames in
// both directions, so the server can push without being asked.
//
//	frame: [FIN+opcode][MASK bit + length][extended length][mask key][payload]
//
// Fragmented messages and ping/pong are not handled.
package websocket

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1" // required by the protocol; not used for security
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"prototypes/23-email-service/internal/mime"
)

const guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const (
	OpText  = 1
	OpClose = 8
)

// AcceptKey proves the server understood the WebSocket request.
func AcceptKey(clientKey string) string {
	sum := sha1.Sum([]byte(clientKey + guid))
	return mime.Base64Encode(sum[:])
}

// Upgrade turns an HTTP request into a raw connection.
func Upgrade(w http.ResponseWriter, r *http.Request) (net.Conn, *bufio.Reader, error) {
	k := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || k == "" {
		http.Error(w, "expected a websocket upgrade", http.StatusBadRequest)
		return nil, nil, errors.New("not a websocket request")
	}
	// Browsers send Origin; refuse pages of other sites reading this mailbox.
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			http.Error(w, "cross-origin refused", http.StatusForbidden)
			return nil, nil, errors.New("cross origin")
		}
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, nil, err
	}
	conn.SetDeadline(time.Time{})
	_, err = fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", AcceptKey(k))
	return conn, rw.Reader, err
}

// WriteFrame sends one unfragmented frame. Clients must XOR-mask their payload
// (so proxies cannot be tricked into caching it); servers must not.
func WriteFrame(w io.Writer, op byte, payload []byte, masked bool) error {
	b := []byte{0x80 | op}
	maskBit := byte(0)
	if masked {
		maskBit = 0x80
	}
	switch n := len(payload); {
	case n < 126:
		b = append(b, maskBit|byte(n))
	case n <= 0xffff:
		b = binary.BigEndian.AppendUint16(append(b, maskBit|126), uint16(n))
	default:
		b = binary.BigEndian.AppendUint64(append(b, maskBit|127), uint64(n))
	}
	if !masked {
		_, err := w.Write(append(b, payload...))
		return err
	}
	var mask [4]byte
	rand.Read(mask[:])
	b = append(b, mask[:]...)
	for i, c := range payload {
		b = append(b, c^mask[i%4])
	}
	_, err := w.Write(b)
	return err
}

func ReadFrame(r io.Reader) (op byte, payload []byte, err error) {
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, nil, err
	}
	op, n := h[0]&0x0f, uint64(h[1]&0x7f)
	if n >= 126 {
		ext := make([]byte, 2)
		if n == 127 {
			ext = make([]byte, 8)
		}
		if _, err := io.ReadFull(r, ext); err != nil {
			return 0, nil, err
		}
		n = 0
		for _, c := range ext {
			n = n<<8 | uint64(c)
		}
	}
	if n > 1<<20 {
		return 0, nil, errors.New("frame too large")
	}
	var mask [4]byte
	if h[1]&0x80 != 0 {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	payload = make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	for i := range payload {
		payload[i] ^= mask[i%4] // all zero when unmasked
	}
	return op, payload, nil
}

// Dial is the client side, used by the demo and tests.
func Dial(addr, path string) (net.Conn, *bufio.Reader, error) {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return nil, nil, err
	}
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	k := mime.Base64Encode([]byte(rand.Text()[:16]))
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", path, addr, k)
	r := bufio.NewReader(conn)
	resp, err := http.ReadResponse(r, nil)
	if err == nil && (resp.StatusCode != 101 || resp.Header.Get("Sec-WebSocket-Accept") != AcceptKey(k)) {
		err = fmt.Errorf("handshake failed: %s", resp.Status)
	}
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	return conn, r, nil
}
