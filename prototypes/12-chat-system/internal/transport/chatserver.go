// Package transport has the two kinds of server from the chapter: STATEFUL
// chat servers holding WebSocket connections, and a STATELESS API server.
package transport

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"prototypes/12-chat-system/internal/discovery"
	"prototypes/12-chat-system/internal/domain"
	"prototypes/12-chat-system/internal/service"
	"prototypes/12-chat-system/internal/websocket"
)

// ChatServer is one stateful server with its own TCP port.
type ChatServer struct {
	ID, Region string
	chat       *service.Chat
	presence   *service.Presence
	registry   *discovery.Registry
	tokens     Tokens
	listener   net.Listener
	http       *http.Server
	stop       chan struct{}

	mu     sync.Mutex
	conns  map[*websocket.Conn]bool
	closed bool
}

// StartChatServer listens on a free local port and registers with discovery.
func StartChatServer(id, region string, chat *service.Chat, presence *service.Presence,
	registry *discovery.Registry, tokens Tokens, renewEvery time.Duration) (*ChatServer, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &ChatServer{ID: id, Region: region, chat: chat, presence: presence, registry: registry,
		tokens: tokens, listener: l, stop: make(chan struct{}), conns: map[*websocket.Conn]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", s.serve)
	s.http = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go s.http.Serve(l)
	s.renew()
	go func() {
		tick := time.NewTicker(renewEvery)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				s.renew()
			case <-s.stop:
				return
			}
		}
	}()
	return s, nil
}

func (s *ChatServer) renew() {
	s.registry.Renew(discovery.Server{ID: s.ID, Region: s.Region, Addr: s.listener.Addr().String(),
		Capacity: 1000, Load: s.Connections()})
}

// Connections is the number of open sockets.
func (s *ChatServer) Connections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.conns)
}

// Kill behaves like a crashed process: sockets drop without a close frame and
// the discovery lease is simply not renewed.
func (s *ChatServer) Kill() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	close(s.stop)
	s.http.Close()
	for c := range s.conns {
		c.Abort()
	}
}

// serve handles one device. The token travels in the URL because browsers
// cannot set headers on a WebSocket; real systems use a short-lived ticket.
func (s *ChatServer) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	user, ok := s.tokens.Verify(q.Get("token"))
	device := q.Get("device")
	if !ok || device == "" {
		http.Error(w, "need a valid token and a device", http.StatusUnauthorized)
		return
	}
	since, _ := strconv.ParseUint(q.Get("since"), 10, 64)
	if q.Get("since") == "latest" {
		since = service.Latest
	}
	conn, err := websocket.Upgrade(w, r)
	if err != nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		conn.Abort()
		return
	}
	s.conns[conn] = true
	s.mu.Unlock()

	write := func(f domain.Frame) error {
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		return conn.WriteText(b)
	}
	session := s.chat.Open(user, device, since)
	done := make(chan struct{})
	var pump sync.WaitGroup
	defer func() {
		close(done)
		conn.Abort()
		pump.Wait()
		session.Close()
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()
	s.presence.Beat(user)
	write(domain.Frame{Type: "ready", Server: s.ID})
	for _, friend := range s.chat.Social.Friends(user) { // who is online right now
		if s.presence.Online(friend) {
			write(domain.Frame{Type: "presence", User: friend, Online: true})
		}
	}
	pump.Go(func() { session.Pump(done, write) })

	for {
		conn.SetReadDeadline(time.Now().Add(3 * s.presence.Timeout)) // reap silent sockets
		data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var f domain.Frame
		if err := json.Unmarshal(data, &f); err != nil {
			write(domain.Frame{Type: "error", Error: "bad json"})
			continue
		}
		switch f.Type {
		case "send":
			m, err := s.chat.Send(user, f.Channel, f.ClientID, f.Body)
			if err != nil {
				msg := "could not send, retry with the same client_id"
				if errors.Is(err, domain.ErrNotMember) || errors.Is(err, domain.ErrBadBody) {
					msg = err.Error()
				}
				write(domain.Frame{Type: "error", ClientID: f.ClientID, Error: msg})
				continue
			}
			write(domain.Frame{Type: "sent", ClientID: f.ClientID, Channel: m.Channel, Seq: m.ID})
		case "ack":
			session.Ack(f.Seq)
		case "heartbeat":
			s.presence.Beat(user)
		case "logout":
			s.presence.Logout(user)
			return
		}
	}
}
