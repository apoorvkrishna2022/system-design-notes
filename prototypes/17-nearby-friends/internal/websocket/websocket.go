// Package websocket is a minimal WebSocket (RFC 6455) written over a raw TCP
// connection, because the persistent two-way connection is the point of this
// chapter.
//
//  1. The client sends an HTTP GET with "Upgrade: websocket" and a random key.
//  2. The server answers 101 and proves it understood by hashing that key.
//  3. From then on both sides exchange frames on the same TCP connection:
//     byte0: FIN bit + opcode      byte1: MASK bit + 7-bit length
//     [2 or 8 bytes extended length] [4 byte mask] payload
//
// Client frames must be XOR-masked so that proxies cannot be tricked into
// caching attacker-chosen bytes. Fragmented messages are not supported here.
package websocket

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1" // required by the protocol for the handshake, not for security
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	opText  = 1
	opClose = 8
	opPing  = 9
	opPong  = 10

	maxFrame = 64 << 10
	wsGUID   = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11" // fixed by the RFC
)

type Conn struct {
	conn   net.Conn
	br     *bufio.Reader
	client bool // clients mask what they send
	wmu    sync.Mutex
}

func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// Upgrade turns an HTTP request into a WebSocket.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || key == "" {
		http.Error(w, "websocket upgrade required", http.StatusUpgradeRequired)
		return nil, errors.New("not a websocket request")
	}
	// Browsers send Origin; refuse pages served from somewhere else.
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			http.Error(w, "bad origin", http.StatusForbidden)
			return nil, errors.New("cross-origin websocket")
		}
	}
	conn, rw, err := http.NewResponseController(w).Hijack() // take over the TCP conn
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", acceptKey(key))
	if err := rw.Flush(); err != nil {
		conn.Close()
		return nil, err
	}
	return &Conn{conn: conn, br: rw.Reader}, nil
}

// Dial is the client half, used by the demo and tests as the "mobile app".
func Dial(addr, path string) (*Conn, error) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	key := base64.StdEncoding.EncodeToString(nonce)
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", path, addr, key)
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if resp.StatusCode != 101 || resp.Header.Get("Sec-WebSocket-Accept") != acceptKey(key) {
		conn.Close()
		return nil, fmt.Errorf("handshake refused: %s", resp.Status)
	}
	return &Conn{conn: conn, br: br, client: true}, nil
}

func (c *Conn) writeFrame(opcode byte, payload []byte) error {
	b := []byte{0x80 | opcode} // FIN set: a whole message in one frame
	mask := byte(0)
	if c.client {
		mask = 0x80
	}
	switch n := len(payload); {
	case n < 126:
		b = append(b, mask|byte(n))
	case n <= 0xFFFF:
		b = binary.BigEndian.AppendUint16(append(b, mask|126), uint16(n))
	default:
		b = binary.BigEndian.AppendUint64(append(b, mask|127), uint64(n))
	}
	if c.client {
		var k [4]byte
		rand.Read(k[:])
		b = append(b, k[:]...)
		for i, p := range payload {
			b = append(b, p^k[i%4])
		}
	} else {
		b = append(b, payload...)
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := c.conn.Write(b)
	return err
}

func (c *Conn) WriteText(p []byte) error { return c.writeFrame(opText, p) }

// ReadText returns the next text message, answering pings on the way.
func (c *Conn) ReadText() ([]byte, error) {
	for {
		var h [2]byte
		if _, err := io.ReadFull(c.br, h[:]); err != nil {
			return nil, err
		}
		fin, opcode, masked, n := h[0]&0x80 != 0, h[0]&0x0F, h[1]&0x80 != 0, uint64(h[1]&0x7F)
		ext := 0
		if n == 126 {
			ext = 2
		} else if n == 127 {
			ext = 8
		}
		if ext > 0 {
			b := make([]byte, 8)
			if _, err := io.ReadFull(c.br, b[8-ext:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(b)
		}
		if !fin || n > maxFrame || masked == c.client {
			return nil, errors.New("websocket protocol error")
		}
		var k [4]byte
		if masked {
			if _, err := io.ReadFull(c.br, k[:]); err != nil {
				return nil, err
			}
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(c.br, p); err != nil {
			return nil, err
		}
		if masked {
			for i := range p {
				p[i] ^= k[i%4]
			}
		}
		switch opcode {
		case opText:
			return p, nil
		case opPing:
			if err := c.writeFrame(opPong, p); err != nil {
				return nil, err
			}
		case opPong:
		case opClose:
			c.writeFrame(opClose, nil)
			return nil, io.EOF
		default:
			return nil, errors.New("unsupported opcode")
		}
	}
}

func (c *Conn) SetReadDeadline(t time.Time) error { return c.conn.SetReadDeadline(t) }
func (c *Conn) Close() error                      { return c.conn.Close() }

// Ping sends a control frame; the peer answers with a pong.
func (c *Conn) Ping(p []byte) error { return c.writeFrame(opPing, p) }
