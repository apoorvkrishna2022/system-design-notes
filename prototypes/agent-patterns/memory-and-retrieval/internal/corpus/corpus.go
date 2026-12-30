// Package corpus holds the document entity, its repository, and the sample
// knowledge base of an invented robot-vacuum maker.
package corpus

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

// Doc is one retrievable chunk.
type Doc struct {
	ID    string
	Title string
	Text  string
}

var (
	ErrNotFound  = errors.New("document not found")
	ErrDuplicate = errors.New("document id already exists")
)

// Repository is all a pattern needs from document storage. In production it is
// a document database or the store behind a search engine.
type Repository interface {
	Add(d Doc) error
	Get(id string) (Doc, error)
	All() []Doc // in insertion order
}

// Memory is the in-process Repository.
type Memory struct {
	mu    sync.RWMutex
	docs  map[string]Doc
	order []string
}

// NewMemory panics on a duplicate id, which is a bug in the sample data.
func NewMemory(docs ...Doc) *Memory {
	m := &Memory{docs: map[string]Doc{}}
	for _, d := range docs {
		if err := m.Add(d); err != nil {
			panic(err)
		}
	}
	return m
}

func (m *Memory) Add(d Doc) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.docs[d.ID]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, d.ID)
	}
	m.docs[d.ID] = d
	m.order = append(m.order, d.ID)
	return nil
}

func (m *Memory) Get(id string) (Doc, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.docs[id]
	if !ok {
		return Doc{}, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	return d, nil
}

func (m *Memory) All() []Doc {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Doc, 0, len(m.order))
	for _, id := range slices.Clone(m.order) {
		out = append(out, m.docs[id])
	}
	return out
}

// Handbook is the shared sample knowledge base.
func Handbook() *Memory {
	return NewMemory(
		Doc{"kb-refund", "Refunds", "Refunds are paid within 14 days after the returned unit arrives."},
		Doc{"kb-return", "Returns", "To return a unit, open a ticket and ship it in the original box."},
		Doc{"kb-err4012", "Error codes", "Error ERR-4012 means the battery pack failed its self test; replace the pack."},
		Doc{"kb-charge", "Charging", "Charge the battery fully before first use; a full charge takes 3 hours."},
		Doc{"kb-warranty", "Warranty", "The warranty covers the drive motor for 24 months and the battery for 12 months."},
		Doc{"kb-firmware", "Firmware", "Firmware updates install overnight while the robot sits on its dock."},
		Doc{"kb-noise", "Noises", "A grinding noise usually means debris is stuck in a wheel; clean the wheel."},
		Doc{"kb-wifi", "Wi-Fi setup", "The robot joins only 2.4 GHz Wi-Fi networks; 5 GHz networks are not listed."},
	)
}

// Catalog holds facts split across documents, so some questions need two hops.
func Catalog() *Memory {
	return NewMemory(
		Doc{"cat-mini", "Dusty Mini", "The Dusty Mini robot uses battery pack BP-2."},
		Doc{"cat-max", "Dusty Max", "The Dusty Max robot uses battery pack BP-9."},
		Doc{"cat-bp2", "Pack BP-2", "Battery pack BP-2 is recalled because it can overheat."},
		Doc{"cat-bp9", "Pack BP-9", "Battery pack BP-9 passed every safety check."},
		Doc{"cat-dock", "Dock", "The charging dock needs one metre of clear floor on each side."},
	)
}
