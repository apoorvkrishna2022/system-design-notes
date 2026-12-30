// Package transport moves bytes: HTTP scraping, UDP push and the HTTP API.
package transport

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// HTTPFetcher scrapes a /metrics page.
type HTTPFetcher struct{ client http.Client }

func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{http.Client{Timeout: 500 * time.Millisecond}}
}

func (f *HTTPFetcher) Fetch(url string) (string, error) {
	resp, err := f.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), err
}

// ListenUDP feeds every packet to handle until the returned closer is closed.
// UDP is fire and forget: a lost packet is lost data, which the chapter
// accepts for metrics.
func ListenUDP(addr string, handle func(string)) (net.PacketConn, error) {
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return nil, err
	}
	go func() {
		buf := make([]byte, 65536)
		for {
			n, _, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			handle(string(buf[:n]))
		}
	}()
	return conn, nil
}

// SendUDP returns a function that sends one packet to addr.
func SendUDP(addr string) func([]byte) error {
	return func(packet []byte) error {
		conn, err := net.Dial("udp", addr)
		if err != nil {
			return err
		}
		defer conn.Close()
		_, err = conn.Write(packet)
		return err
	}
}
