// Command prototype creates per-tenant notification campaigns by cloning a
// preconfigured template instead of building each one from nothing.
package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
)

type Retry struct{ Max, BackoffSec int }

// Campaign mixes value fields with reference types (map, slice, pointer).
// The reference types are exactly what a plain struct copy does NOT copy.
type Campaign struct {
	Name     string
	Headers  map[string]string
	Channels []string
	Retry    *Retry
}

// Clone is the prototype method: the type itself knows how to copy its insides.
// Every new reference field must be added here (the test guards this).
func (c *Campaign) Clone() *Campaign {
	cp := *c
	cp.Headers = maps.Clone(c.Headers)
	cp.Channels = slices.Clone(c.Channels)
	if c.Retry != nil {
		r := *c.Retry
		cp.Retry = &r
	}
	return &cp
}

var ErrNoTemplate = errors.New("no such template")

// Templates is a prototype registry. It clones on the way in AND on the way
// out, so no caller ever holds the master copy.
type Templates struct {
	mu sync.RWMutex
	m  map[string]*Campaign
}

func NewTemplates() *Templates { return &Templates{m: map[string]*Campaign{}} }

func (t *Templates) Register(key string, c *Campaign) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[key] = c.Clone()
}

func (t *Templates) New(key string) (*Campaign, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	c, ok := t.m[key]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoTemplate, key)
	}
	return c.Clone(), nil
}

func base() *Campaign {
	return &Campaign{
		Name:     "order-shipped",
		Headers:  map[string]string{"From": "noreply@shop.test"},
		Channels: []string{"email", "push"},
		Retry:    &Retry{Max: 3, BackoffSec: 10},
	}
}

func customise(c *Campaign) {
	c.Name = "order-shipped/acme"
	c.Headers["From"] = "orders@acme.test"
	c.Channels[1] = "sms"
	c.Retry.Max = 10
}

func dump(label string, c *Campaign) {
	fmt.Printf("  %-9s name=%-18s from=%-18s channels=%v retry=%d\n",
		label, c.Name, c.Headers["From"], c.Channels, c.Retry.Max)
}

func main() {
	fmt.Println("WITHOUT prototype (shallow copy `tenant := *template`):")
	template := base()
	tenant := *template
	customise(&tenant)
	dump("tenant", &tenant)
	dump("template", template)
	fmt.Println("  -> every other tenant now sends mail from acme")

	fmt.Println("WITH prototype (registry + deep Clone):")
	reg := NewTemplates()
	reg.Register("shipped", base())
	acme, _ := reg.New("shipped")
	customise(acme)
	other, _ := reg.New("shipped")
	dump("acme", acme)
	dump("globex", other)
	_, err := reg.New("refund")
	fmt.Println("  ", err)
}
