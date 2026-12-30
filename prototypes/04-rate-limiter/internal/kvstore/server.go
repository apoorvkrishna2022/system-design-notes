// Package kvstore is a tiny Redis stand-in: a TCP server holding the counters
// that all gateway instances share. Like Redis it executes one command at a
// time (the mutex), so a single command is atomic but a sequence of commands
// is NOT.
package kvstore

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/ratelimit"
	"prototypes/04-rate-limiter/internal/resp"
)

type Server struct {
	ln    net.Listener
	delay time.Duration // simulated network round trip

	mu       sync.Mutex
	data     map[string]*entry
	conns    map[net.Conn]bool
	commands int
	closed   bool
	wg       sync.WaitGroup
}

type entry struct {
	value   string
	limiter ratelimit.Limiter // state used by TAKE
	spec    domain.Spec
	expires time.Time
}

func Start(addr string, delay time.Duration) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s := &Server{ln: ln, delay: delay, data: map[string]*entry{}, conns: map[net.Conn]bool{}}
	s.wg.Add(1)
	go s.accept()
	return s, nil
}

func (s *Server) Addr() string  { return s.ln.Addr().String() }
func (s *Server) Commands() int { s.mu.Lock(); defer s.mu.Unlock(); return s.commands }

// Close simulates the store crashing: connections drop.
func (s *Server) Close() {
	s.mu.Lock()
	s.closed = true
	for c := range s.conns {
		c.Close()
	}
	s.mu.Unlock()
	s.ln.Close()
	s.wg.Wait()
}

func (s *Server) accept() {
	defer s.wg.Done()
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			c.Close()
			return
		}
		s.conns[c] = true
		s.wg.Add(1)
		s.mu.Unlock()
		go s.serve(c)
	}
}

func (s *Server) serve(c net.Conn) {
	defer func() {
		s.mu.Lock()
		delete(s.conns, c)
		s.mu.Unlock()
		c.Close()
		s.wg.Done()
	}()
	r := bufio.NewReader(c)
	for {
		args, err := resp.ReadCommand(r)
		if err != nil {
			return
		}
		time.Sleep(s.delay)
		if _, err := c.Write([]byte(s.exec(args))); err != nil {
			return
		}
	}
}

// live returns the entry for key unless it has expired.
func (s *Server) live(key string, now time.Time) *entry {
	e := s.data[key]
	if e != nil && !e.expires.IsZero() && now.After(e.expires) {
		delete(s.data, key)
		return nil
	}
	return e
}

var arity = map[string]int{"GET": 2, "SET": 3, "SETNX": 4, "DELIF": 3, "INCR": 2, "PEXPIRE": 3, "TAKE": 6}

func (s *Server) exec(a []string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands++
	now := time.Now() // ONE clock for all gateways, so their skew cannot matter
	cmd := strings.ToUpper(a[0])
	if n, ok := arity[cmd]; !ok || len(a) != n {
		return resp.Error("unknown command or wrong number of arguments")
	}
	key := a[1]
	e := s.live(key, now)
	switch cmd {
	case "GET":
		if e == nil {
			return resp.Null
		}
		return resp.String(e.value)
	case "SET":
		s.data[key] = &entry{value: a[2]}
		return resp.OK
	case "SETNX": // SETNX key value ttlMillis: set only if absent (a lock)
		ms, err := strconv.Atoi(a[3])
		if err != nil {
			return resp.Error("bad ttl")
		}
		if e != nil {
			return resp.Int(0)
		}
		s.data[key] = &entry{value: a[2], expires: now.Add(time.Duration(ms) * time.Millisecond)}
		return resp.Int(1)
	case "DELIF": // delete only if we still own the lock
		if e != nil && e.value == a[2] {
			delete(s.data, key)
			return resp.Int(1)
		}
		return resp.Int(0)
	case "INCR":
		if e == nil {
			e = &entry{value: "0"}
			s.data[key] = e
		}
		n, err := strconv.ParseInt(e.value, 10, 64)
		if err != nil {
			return resp.Error("value is not an integer")
		}
		e.value = strconv.FormatInt(n+1, 10)
		return resp.Int(n + 1)
	case "PEXPIRE":
		ms, err := strconv.Atoi(a[2])
		if err != nil || e == nil {
			return resp.Int(0)
		}
		e.expires = now.Add(time.Duration(ms) * time.Millisecond)
		return resp.Int(1)
	default: // TAKE
		return s.take(a, e, now)
	}
}

// take is the equivalent of a Redis Lua script: read, decide and write happen
// inside the store as one uninterruptible step, in one round trip.
// TAKE key algorithm limit windowMillis burst
func (s *Server) take(a []string, e *entry, now time.Time) string {
	limit, err1 := strconv.Atoi(a[3])
	ms, err2 := strconv.Atoi(a[4])
	burst, err3 := strconv.Atoi(a[5])
	if err1 != nil || err2 != nil || err3 != nil {
		return resp.Error("bad arguments")
	}
	spec := domain.Spec{Algorithm: a[2], Limit: limit, Window: time.Duration(ms) * time.Millisecond, Burst: burst}
	if e == nil || e.limiter == nil || e.spec != spec { // new key, or the rule changed
		l, err := ratelimit.New(spec)
		if err != nil {
			return resp.Error(err.Error())
		}
		e = &entry{limiter: l, spec: spec}
		s.data[a[1]] = e
	}
	d := e.limiter.Allow(now)
	// Idle keys expire once forgetting them can no longer change an answer.
	e.expires = now.Add(max(d.Reset, 2*spec.Window))
	var allowed int64
	if d.Allowed {
		allowed = 1
	}
	return resp.Ints(allowed, int64(d.Limit), int64(d.Remaining),
		d.RetryAfter.Microseconds(), d.Reset.Microseconds(), d.Delay.Microseconds())
}
