// Command factory-method shows a delivery algorithm (connect, send, retry)
// that is written once and lets each channel decide which connection to create.
package main

import (
	"errors"
	"fmt"
	"strings"
)

// Conn is the product: one live connection to a provider.
type Conn interface {
	Send(to, msg string) error
	Close()
}

// Channel is the creator. NewConn is the factory method: the shared algorithm
// calls it without knowing which concrete Conn it gets back.
type Channel interface {
	Name() string
	NewConn() (Conn, error)
}

var errReset = errors.New("connection reset by provider")

// wire records what "went over the network" and can fail the first N sends.
type wire struct {
	log      []string
	failNext int
	opened   int
	closed   int
}

func (w *wire) transmit(frame string) error {
	if w.failNext > 0 {
		w.failNext--
		return errReset
	}
	w.log = append(w.log, frame)
	return nil
}

type emailConn struct{ w *wire }

func (c emailConn) Send(to, msg string) error {
	return c.w.transmit(fmt.Sprintf("MAIL TO:<%s> DATA %q", to, msg))
}
func (c emailConn) Close() { c.w.closed++ }

type smsConn struct{ w *wire }

func (c smsConn) Send(to, msg string) error {
	if len(msg) > 160 {
		msg = msg[:157] + "..."
	}
	return c.w.transmit(fmt.Sprintf("SUBMIT_SM dst=%s len=%d", to, len(msg)))
}
func (c smsConn) Close() { c.w.closed++ }

// Email and SMS are concrete creators.
type Email struct{ w *wire }
type SMS struct{ w *wire }

func (Email) Name() string             { return "email" }
func (e Email) NewConn() (Conn, error) { e.w.opened++; return emailConn{e.w}, nil }
func (SMS) Name() string               { return "sms" }
func (s SMS) NewConn() (Conn, error)   { s.w.opened++; return smsConn{s.w}, nil }

// Deliver is the algorithm that never changes. A broken connection is thrown
// away and the factory method is asked for a new one.
func Deliver(ch Channel, to, msg string, attempts int) (used int, err error) {
	for used = 1; used <= attempts; used++ {
		var c Conn
		if c, err = ch.NewConn(); err != nil {
			continue
		}
		err = c.Send(to, msg)
		c.Close()
		if err == nil {
			return used, nil
		}
	}
	return attempts, fmt.Errorf("%s: gave up after %d attempts: %w", ch.Name(), attempts, err)
}

// deliverWithout fuses "which connection" with "how to retry". Every new
// channel adds a branch here, and each branch can get the retry rules wrong.
func deliverWithout(kind string, w *wire, to, msg string) error {
	switch kind {
	case "email":
		for i := 0; i < 3; i++ {
			w.opened++
			c := emailConn{w}
			err := c.Send(to, msg)
			c.Close()
			if err == nil {
				return nil
			}
		}
		return errReset
	case "sms":
		w.opened++
		return smsConn{w}.Send(to, msg) // forgot to retry AND to close
	}
	return fmt.Errorf("unknown channel %q", kind)
}

func main() {
	long := "Your order has shipped. " + strings.Repeat("Details. ", 20)

	fmt.Println("WITHOUT factory method (one switch, retry copied per branch):")
	w := &wire{failNext: 1}
	err := deliverWithout("sms", w, "+91-90000", long)
	fmt.Printf("  sms after one network blip: err=%v, opened=%d closed=%d (leak)\n", err, w.opened, w.closed)

	fmt.Println("WITH factory method (retry written once in Deliver):")
	w = &wire{}
	for _, ch := range []Channel{Email{w}, SMS{w}} {
		w.failNext = 1
		n, err := Deliver(ch, "asha@example.test", long, 3)
		fmt.Printf("  %-5s attempts=%d err=%v\n", ch.Name(), n, err)
	}
	fmt.Printf("  connections opened=%d closed=%d\n", w.opened, w.closed)
	for _, f := range w.log {
		fmt.Printf("  wire: %.70s\n", f)
	}
	w.failNext = 5
	_, err = Deliver(SMS{w}, "+91-90000", "hi", 3)
	fmt.Println("  provider down:", err)
}
