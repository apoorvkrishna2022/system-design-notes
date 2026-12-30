// Package service is the business logic of the connection (WebSocket) servers.
// It knows storage only through the repository interfaces.
package service

import (
	"errors"
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/geohash"
	"prototypes/17-nearby-friends/internal/pubsub"
	"prototypes/17-nearby-friends/internal/queue"
	"prototypes/17-nearby-friends/internal/repository"
	"strings"
	"sync"
	"time"
)

// Session is one connected phone.
type Session struct {
	User      string
	Out       *queue.Queue[domain.Event]
	strangers bool
	loc       *domain.Loc // last own location, kept in memory for distance checks
	visible   map[string]bool
	geo       []string // geohash channels joined (strangers mode)
}

// Bus is the pub/sub cluster as seen by a connection server.
type Bus interface {
	Node(channel string) *pubsub.Node // current owner of a channel
	Watch(onChange func())            // ring membership changed
}

// Backend bundles the shared infrastructure every connection server talks to.
type Backend struct {
	Friends repository.FriendRepository
	Cache   repository.LocationRepository
	History repository.HistoryRepository
	Bus     Bus
	Radius  float64
	Now     func() time.Time
}

// outboxSize bounds what a slow phone may have waiting.
const outboxSize = 64

// ConnServer is one stateful WebSocket server. It subscribes to the pub/sub
// channel of every friend of every user connected to it, ONCE per channel
// however many local users care.
type ConnServer struct {
	Name     string
	b        *Backend
	mu       sync.Mutex
	sessions map[string]*Session
	watchers map[string]map[string]bool // channel -> local users interested
	on       map[string]placement       // channel -> where we subscribed
	inbox    *queue.Queue[domain.Message]
	draining bool
	// counters
	Forwarded, Filtered, Resubscribed int
}

func NewConnServer(name string, b *Backend) *ConnServer {
	s := &ConnServer{Name: name, b: b, sessions: map[string]*Session{}, watchers: map[string]map[string]bool{},
		on: map[string]placement{}, inbox: queue.New[domain.Message](1 << 14)}
	b.Bus.Watch(s.Rebalance)
	go func() {
		for {
			m, ok := s.inbox.Pop()
			if !ok {
				return
			}
			s.dispatch(m)
		}
	}()
	return s
}

// UserChannel is the pub/sub channel carrying one user's updates.
func UserChannel(u string) string { return "user:" + u }

type placement struct {
	node *pubsub.Node
	boot int // the node's restart counter when we subscribed
}

// subscribe places one channel on its current owner. Callers hold mu.
func (s *ConnServer) subscribe(ch string) bool {
	n := s.b.Bus.Node(ch)
	if n == nil {
		return false
	}
	s.on[ch] = placement{n, n.Boot()}
	n.Subscribe(ch, s.inbox)
	return true
}

// watch / unwatch keep one broker subscription per channel. Callers hold mu.
func (s *ConnServer) watch(ch, user string) {
	if s.watchers[ch] == nil {
		s.watchers[ch] = map[string]bool{}
		s.subscribe(ch)
	}
	s.watchers[ch][user] = true
}

func (s *ConnServer) unwatch(ch, user string) {
	delete(s.watchers[ch], user)
	if len(s.watchers[ch]) == 0 {
		delete(s.watchers, ch)
		if p, ok := s.on[ch]; ok {
			p.node.Unsubscribe(ch, s.inbox)
			delete(s.on, ch)
		}
	}
}

// Rebalance moves subscriptions whose owner changed on the hash ring, and
// redoes those lost because a node restarted empty.
func (s *ConnServer) Rebalance() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.watchers {
		old, had := s.on[ch]
		n := s.b.Bus.Node(ch)
		if had && n == old.node && n.Boot() == old.boot {
			continue
		}
		if had {
			old.node.Unsubscribe(ch, s.inbox)
			delete(s.on, ch)
		}
		if s.subscribe(ch) {
			s.Resubscribed++
		}
	}
}

// Connect is the client initialisation routine: subscribe to all friends and
// send the positions the cache already has.
func (s *ConnServer) Connect(user string, loc domain.Loc, strangers bool) (*Session, error) {
	s.mu.Lock()
	if s.draining {
		s.mu.Unlock()
		return nil, errors.New("server is draining")
	}
	if old := s.sessions[user]; old != nil {
		s.drop(old)
	}
	sess := &Session{User: user, Out: queue.New[domain.Event](outboxSize), strangers: strangers, visible: map[string]bool{}}
	s.sessions[user] = sess
	loc.TS = s.b.Now().UnixMilli()
	sess.loc = &loc
	for _, f := range s.b.Friends.Of(user) {
		s.watch(UserChannel(f), user) // subscribe first so no update slips by
		if l, ok := s.b.Cache.Get(f); ok {
			s.offer(sess, f, l)
		}
	}
	s.mu.Unlock()
	return sess, s.Update(user, loc)
}

// Update is the periodic location update (every 30 s on a real phone).
func (s *ConnServer) Update(user string, l domain.Loc) error {
	s.mu.Lock()
	sess := s.sessions[user]
	if sess == nil {
		s.mu.Unlock()
		return errors.New("not connected")
	}
	l.TS = s.b.Now().UnixMilli()
	sess.loc = &l
	var cells []string
	if sess.strangers {
		cell := "geo:" + geohash.Encode(l.Lat, l.Lon, 6)
		cells = []string{cell}
		var around []string
		for _, c := range geohash.Cells(l.Lat, l.Lon, 6) {
			around = append(around, "geo:"+c)
		}
		for _, c := range around {
			s.watch(c, user)
		}
		for _, c := range sess.geo {
			if !contains(around, c) {
				s.unwatch(c, user)
			}
		}
		sess.geo = around
	}
	s.mu.Unlock()

	if err := s.b.History.Append(user, l); err != nil { // 1. history
		return err
	}
	s.b.Cache.Set(user, l) // 2. latest location, TTL refreshed
	for _, ch := range append(cells, UserChannel(user)) {
		if n := s.b.Bus.Node(ch); n != nil { // 3. publish to own channel
			n.Publish(domain.Message{Channel: ch, User: user, Loc: l})
		}
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// offer applies the distance filter for one recipient. Callers hold mu.
func (s *ConnServer) offer(sess *Session, friend string, l domain.Loc) {
	d := domain.Distance(*sess.loc, l)
	switch {
	case d <= s.b.Radius:
		sess.visible[friend] = true
		s.Forwarded++
		sess.Out.Push(domain.Event{Type: "friend", User: friend, Meters: d, Loc: &l})
	case sess.visible[friend]: // was nearby, walked away
		delete(sess.visible, friend)
		sess.Out.Push(domain.Event{Type: "friend_gone", User: friend})
	default:
		s.Filtered++
	}
}

func (s *ConnServer) dispatch(m domain.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for u := range s.watchers[m.Channel] {
		sess := s.sessions[u]
		if sess == nil || u == m.User {
			continue
		}
		if strings.HasPrefix(m.Channel, "geo:") {
			if d := domain.Distance(*sess.loc, m.Loc); d <= s.b.Radius {
				sess.Out.Push(domain.Event{Type: "stranger", User: m.User, Meters: d, Loc: &m.Loc})
			}
			continue
		}
		s.offer(sess, m.User, m.Loc)
	}
}

// FriendAdded / FriendRemoved are the callbacks for friendship changes.
func (s *ConnServer) FriendAdded(user, friend string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess := s.sessions[user]; sess != nil {
		s.watch(UserChannel(friend), user)
		if l, ok := s.b.Cache.Get(friend); ok {
			s.offer(sess, friend, l)
		}
	}
}

func (s *ConnServer) FriendRemoved(user, friend string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess := s.sessions[user]; sess != nil {
		s.unwatch(UserChannel(friend), user)
		delete(sess.visible, friend)
		sess.Out.Push(domain.Event{Type: "friend_gone", User: friend})
	}
}

func (s *ConnServer) drop(sess *Session) {
	for _, f := range s.b.Friends.Of(sess.User) {
		s.unwatch(UserChannel(f), sess.User)
	}
	for _, c := range sess.geo {
		s.unwatch(c, sess.User)
	}
	delete(s.sessions, sess.User)
	sess.Out.Close()
}

// Disconnect ends a session if it is still the current one for that user.
func (s *ConnServer) Disconnect(sess *Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sessions[sess.User] == sess {
		s.drop(sess)
	}
}

// Draining reports whether the server refuses new connections.
func (s *ConnServer) Draining() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.draining
}

// Undrain puts a server back into rotation after a deploy.
func (s *ConnServer) Undrain() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draining = false
}

// Drain prepares the server for removal: refuse new connections and ask every
// client to reconnect elsewhere.
func (s *ConnServer) Drain() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draining = true
	n := len(s.sessions)
	for _, sess := range s.sessions {
		sess.Out.Push(domain.Event{Type: "reconnect"})
		s.drop(sess)
	}
	return n
}

func (s *ConnServer) Lookup(user string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[user]
}

func (s *ConnServer) Stats() (sessions, channels, forwarded, filtered, resubscribed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sessions), len(s.watchers), s.Forwarded, s.Filtered, s.Resubscribed
}
