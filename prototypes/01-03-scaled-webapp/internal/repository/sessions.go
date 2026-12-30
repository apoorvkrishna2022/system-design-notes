package repository

import "sync"

// Sessions is an in-memory SessionRepository. One instance inside each web
// server makes the servers stateful; one instance shared by all of them (Redis
// in production) makes the web tier stateless.
type Sessions struct{ m sync.Map }

func (s *Sessions) Put(token, user string) { s.m.Store(token, user) }

func (s *Sessions) Get(token string) (string, bool) {
	v, ok := s.m.Load(token)
	if !ok {
		return "", false
	}
	return v.(string), true
}
