// Package client is a chat app without a screen: it connects, heartbeats,
// acknowledges what it receives and remembers its cursor across reconnects.
package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/websocket"
)

// Device is one of a user's devices.
type Device struct {
	User, Name string
	Cursor     uint64 // highest inbox seq stored on this device
	Server     string

	mu       sync.Mutex
	conn     *websocket.Conn
	got      []domain.Entry
	sent     map[string]uint64
	presence []domain.Frame
	changed  chan struct{}
	stop     chan struct{}
}

// New returns a device that is not connected yet.
func New(user, name string) *Device {
	return &Device{User: user, Name: name, sent: map[string]uint64{}, changed: make(chan struct{})}
}

// Connect dials a chat server. since is "" to resume from this device's
// cursor, or "latest" to skip synchronisation.
func (d *Device) Connect(wsURL, token string, heartbeat time.Duration, since string) error {
	if since == "" {
		since = fmt.Sprint(d.Cursor)
	}
	q := url.Values{"token": {token}, "device": {d.Name}, "since": {since}}
	conn, err := websocket.Dial(wsURL + "?" + q.Encode())
	if err != nil {
		return err
	}
	stop := make(chan struct{})
	d.mu.Lock()
	d.conn, d.stop, d.Server = conn, stop, ""
	d.mu.Unlock()
	go d.read(conn)
	if heartbeat > 0 {
		go func() {
			tick := time.NewTicker(heartbeat)
			defer tick.Stop()
			for {
				select {
				case <-tick.C:
					if d.write(conn, domain.Frame{Type: "heartbeat"}) != nil {
						return
					}
				case <-stop:
					return
				}
			}
		}()
	}
	return d.Wait(func() bool { return d.Server != "" })
}

func (d *Device) write(conn *websocket.Conn, f domain.Frame) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return conn.WriteText(b)
}

func (d *Device) read(conn *websocket.Conn) {
	for {
		data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var f domain.Frame
		if json.Unmarshal(data, &f) != nil {
			continue
		}
		d.mu.Lock()
		switch {
		case f.Type == "ready":
			d.Server = f.Server
		case f.Type == "message" && f.Entry.Seq > d.Cursor:
			d.got, d.Cursor = append(d.got, *f.Entry), f.Entry.Seq
			d.write(conn, domain.Frame{Type: "ack", Seq: f.Entry.Seq})
		case f.Type == "sent":
			d.sent[f.ClientID] = f.Seq
		case f.Type == "presence":
			d.presence = append(d.presence, f)
		}
		close(d.changed)
		d.changed = make(chan struct{})
		d.mu.Unlock()
	}
}

// Wait blocks until cond (called with the lock held) is true.
func (d *Device) Wait(cond func() bool) error {
	deadline := time.After(3 * time.Second)
	for {
		d.mu.Lock()
		ok, changed := cond(), d.changed
		d.mu.Unlock()
		if ok {
			return nil
		}
		select {
		case <-changed:
		case <-deadline:
			return errors.New(d.User + "/" + d.Name + ": timed out")
		}
	}
}

// Send sends a message and waits for the server's "sent".
func (d *Device) Send(channel, clientID, body string) (uint64, error) {
	d.mu.Lock()
	conn := d.conn
	delete(d.sent, clientID)
	d.mu.Unlock()
	if err := d.write(conn, domain.Frame{Type: "send", Channel: channel, ClientID: clientID, Body: body}); err != nil {
		return 0, err
	}
	var id uint64
	err := d.Wait(func() bool { v, ok := d.sent[clientID]; id = v; return ok })
	return id, err
}

// WaitMessages waits until the device holds n messages.
func (d *Device) WaitMessages(n int) error { return d.Wait(func() bool { return len(d.got) >= n }) }

// Messages returns everything received so far.
func (d *Device) Messages() []domain.Entry {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]domain.Entry(nil), d.got...)
}

// Presence returns the presence changes seen.
func (d *Device) Presence() []domain.Frame {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]domain.Frame(nil), d.presence...)
}

// Drop loses the connection without a goodbye, like a phone in a tunnel.
func (d *Device) Drop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.conn != nil {
		d.conn.Abort()
		close(d.stop)
		d.conn = nil
	}
}
