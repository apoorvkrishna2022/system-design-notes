package websocket

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// A WebSocket starts life as an HTTP GET asking to "Upgrade". The server proves
// it understood by hashing the client's random key together with this fixed
// string (SHA-1 is required by the RFC; it is not used for security).
const magic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + magic))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// Upgrade turns an HTTP request into a WebSocket connection.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	// Browsers let any web page open a socket to any host, sending an Origin
	// header. Without this check an evil page could talk to a local server.
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return nil, errors.New("websocket: origin not allowed")
		}
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if r.Method != http.MethodGet || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		!strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") ||
		r.Header.Get("Sec-WebSocket-Version") != "13" || key == "" {
		http.Error(w, "not a websocket handshake", http.StatusBadRequest)
		return nil, errors.New("websocket: bad handshake")
	}
	hj, ok := w.(http.Hijacker) // take the TCP connection away from net/http
	if !ok {
		return nil, errors.New("websocket: cannot hijack")
	}
	raw, rw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}
	raw.SetDeadline(time.Time{})
	_, err = fmt.Fprintf(raw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n"+
		"Connection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", acceptKey(key))
	if err != nil {
		raw.Close()
		return nil, err
	}
	return &Conn{raw: raw, r: rw.Reader}, nil
}

// Dial opens a client connection to a ws:// URL.
func Dial(rawURL string) (*Conn, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "ws" {
		return nil, errors.New("websocket: need a ws:// url")
	}
	raw, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	key := base64.StdEncoding.EncodeToString(nonce)
	fmt.Fprintf(raw, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"+
		"Sec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", u.RequestURI(), u.Host, key)
	br := bufio.NewReader(raw)
	raw.SetReadDeadline(time.Now().Add(3 * time.Second))
	res, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil || res.StatusCode != 101 || res.Header.Get("Sec-WebSocket-Accept") != acceptKey(key) {
		raw.Close()
		return nil, fmt.Errorf("websocket: handshake failed: %v", err)
	}
	raw.SetReadDeadline(time.Time{})
	return &Conn{raw: raw, r: br, isClient: true}, nil
}
