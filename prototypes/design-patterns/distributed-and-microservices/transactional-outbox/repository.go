package main

import "sync"

type Order struct{ ID string }

type Message struct {
	ID, Payload string
	Sent        bool
}

// Tx is what business code may do atomically.
type Tx interface {
	SaveOrder(Order)
	AddToOutbox(Message)
}

// Repository is the only thing the service and relay know about storage.
type Repository interface {
	Atomically(fn func(Tx) error) error
	Unsent() []Message
	MarkSent(id string)
}

// MemDB simulates a relational database: writes are staged and applied only if
// the transaction function succeeds.
type MemDB struct {
	mu     sync.Mutex
	Orders map[string]Order
	outbox []Message
}

func NewMemDB() *MemDB { return &MemDB{Orders: map[string]Order{}} }

type staged struct {
	orders []Order
	msgs   []Message
}

func (s *staged) SaveOrder(o Order)     { s.orders = append(s.orders, o) }
func (s *staged) AddToOutbox(m Message) { s.msgs = append(s.msgs, m) }

func (db *MemDB) Atomically(fn func(Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	s := &staged{}
	if err := fn(s); err != nil {
		return err // rollback: nothing staged is applied
	}
	for _, o := range s.orders {
		db.Orders[o.ID] = o
	}
	db.outbox = append(db.outbox, s.msgs...)
	return nil
}

func (db *MemDB) Unsent() []Message {
	db.mu.Lock()
	defer db.mu.Unlock()
	var out []Message
	for _, m := range db.outbox {
		if !m.Sent {
			out = append(out, m)
		}
	}
	return out
}

func (db *MemDB) MarkSent(id string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for i := range db.outbox {
		if db.outbox[i].ID == id {
			db.outbox[i].Sent = true
		}
	}
}
