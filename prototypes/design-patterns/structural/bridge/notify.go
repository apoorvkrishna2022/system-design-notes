package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Channel is the implementation side of the bridge: HOW bytes are delivered.
type Channel interface {
	Name() string
	Limit() int // max body length in runes, 0 = no limit
	Deliver(to, body string) error
}

// Outbox records deliveries; it stands in for SMTP, an SMS gateway or a push
// service.
type Outbox struct {
	mu   sync.Mutex
	name string
	max  int
	down bool
	Sent []string
}

func NewOutbox(name string, max int) *Outbox { return &Outbox{name: name, max: max} }
func (o *Outbox) Name() string               { return o.name }
func (o *Outbox) Limit() int                 { return o.max }

// SetDown simulates an outage.
func (o *Outbox) SetDown(d bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.down = d
}

func (o *Outbox) Deliver(to, body string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.down {
		return errors.New(o.name + " is down")
	}
	if o.max > 0 && len([]rune(body)) > o.max {
		return fmt.Errorf("%s rejects %d runes (max %d)", o.name, len([]rune(body)), o.max)
	}
	o.Sent = append(o.Sent, to+": "+body)
	return nil
}

// fit is written once and applies to every kind of notification.
func fit(body string, max int) string {
	r := []rune(body)
	if max <= 0 || len(r) <= max {
		return body
	}
	return string(r[:max-3]) + "..."
}

// Notification is the abstraction side: WHAT is said and with which policy.
type Notification interface {
	Send(c Channel, to string) error
}

// Alert is urgent: if the channel fails it falls back to another one.
type Alert struct {
	Service, Detail string
	Fallback        Channel
}

func (a Alert) Send(c Channel, to string) error {
	body := "ALERT " + a.Service + ": " + a.Detail
	err := c.Deliver(to, fit(body, c.Limit()))
	if err != nil && a.Fallback != nil {
		return a.Fallback.Deliver(to, fit(body, a.Fallback.Limit()))
	}
	return err
}

// Digest batches many items into one message.
type Digest struct{ Items []string }

func (d Digest) Send(c Channel, to string) error {
	body := fmt.Sprintf("%d updates: %s", len(d.Items), strings.Join(d.Items, "; "))
	return c.Deliver(to, fit(body, c.Limit()))
}

// OTP must never be truncated: a cut code is worse than an error.
type OTP struct{ Code string }

func (o OTP) Send(c Channel, to string) error {
	return c.Deliver(to, "Your code is "+o.Code)
}
