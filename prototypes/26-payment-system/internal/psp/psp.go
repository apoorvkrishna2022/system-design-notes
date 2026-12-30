// Package psp is a fake Payment Service Provider. It owns the card data (we only
// ever see a token), deduplicates charges by our nonce, reports results by
// signed webhook, and publishes a settlement file. Faults can be injected per
// order to reproduce the unhappy paths. It is a simulator, not a processor.
package psp

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"prototypes/26-payment-system/internal/broker"
	"prototypes/26-payment-system/internal/domain"
	"prototypes/26-payment-system/internal/signature"
	"prototypes/26-payment-system/internal/sim"
)

// Fault is a misbehaviour to inject into the next charge attempt of an order.
type Fault int

// Faults.
const (
	FaultNone             Fault = iota
	FaultTimeoutAfterWork       // card is charged but the response is lost
	FaultUnavailable            // 503 with Retry-After, nothing charged
	FaultWebhookLost            // charge works, its webhook never arrives
	FaultWebhookTwice           // webhook delivered twice
	FaultBlackhole              // charged, but the response AND the webhook are lost
)

var (
	ErrTimeout = errors.New("psp: request timed out (outcome unknown)")
	ErrUnknown = errors.New("psp: no such charge")
)

// PSP simulates the external provider.
type PSP struct {
	sim      *sim.Sim
	secret   []byte
	faults   map[string][]Fault
	sessions map[string]pspSession // token -> registration
	charges  []*domain.Charge
	byNonce  map[string]*domain.Charge
	events   int
	// NoDedup turns off nonce deduplication to show why it matters.
	NoDedup bool
	Deliver func(signatureHeader string, body []byte)
}

type pspSession struct {
	nonce, card string
	amount      domain.Cents
}

// NewPSP builds a provider that signs webhooks with secret.
func NewPSP(s *sim.Sim, secret []byte) *PSP {
	return &PSP{sim: s, secret: secret, faults: map[string][]Fault{},
		sessions: map[string]pspSession{}, byNonce: map[string]*domain.Charge{}}
}

// Inject queues faults for an order, consumed one per charge attempt.
func (p *PSP) Inject(orderID string, f ...Fault) {
	p.faults[orderID] = append(p.faults[orderID], f...)
}

// Register is step one of the hosted-page flow: we send amount and a nonce (the
// payment order id), the PSP returns a token. card stands for what the buyer
// types into the PSP's own page.
func (p *PSP) Register(nonce, card string, amount domain.Cents) string {
	token := "tok_" + nonce
	if _, ok := p.sessions[token]; !ok {
		p.sessions[token] = pspSession{nonce, card, amount}
	}
	return token
}

// Charge executes the registered payment.
func (p *PSP) Charge(token string) (domain.Charge, error) {
	s, ok := p.sessions[token]
	if !ok {
		return domain.Charge{}, ErrUnknown
	}
	var fault Fault
	if q := p.faults[s.nonce]; len(q) > 0 {
		fault, p.faults[s.nonce] = q[0], q[1:]
	}
	if fault == FaultUnavailable {
		return domain.Charge{}, broker.RetryAfter{D: 3 * time.Second}
	}
	if old := p.byNonce[s.nonce]; old != nil && !p.NoDedup {
		if fault == FaultTimeoutAfterWork || fault == FaultBlackhole {
			return domain.Charge{}, ErrTimeout
		}
		return *old, nil // same nonce: return the original, charge nothing
	}
	c := &domain.Charge{Ref: fmt.Sprintf("ch_%03d", len(p.charges)+1), Nonce: s.nonce, Amount: s.amount, Status: "succeeded"}
	switch s.card {
	case "card_declined":
		c.Status = "failed"
	case "card_3ds": // needs the buyer to authenticate; finishes much later
		c.Status = "pending"
		p.sim.After(20*time.Minute, func() {
			c.Status = "succeeded"
			p.notify(c, fault)
		})
	}
	p.charges = append(p.charges, c)
	p.byNonce[s.nonce] = c
	if c.Status != "pending" {
		p.notify(c, fault)
	}
	if fault == FaultTimeoutAfterWork || fault == FaultBlackhole {
		return domain.Charge{}, ErrTimeout
	}
	return *c, nil
}

func (p *PSP) notify(c *domain.Charge, fault Fault) {
	if fault == FaultWebhookLost || fault == FaultBlackhole {
		return
	}
	p.events++
	body, _ := json.Marshal(domain.WebhookEvent{ID: fmt.Sprintf("evt_%03d", p.events), OrderID: c.Nonce, Status: c.Status})
	n := 1
	if fault == FaultWebhookTwice {
		n = 2
	}
	for i := range n {
		p.sim.After(time.Duration(2+i)*time.Second, func() {
			p.Deliver(signature.Sign(p.secret, body, p.sim.Now()), body)
		})
	}
}

// Status lets us poll when a webhook does not show up.
func (p *PSP) Status(nonce string) (domain.Charge, error) {
	if c := p.byNonce[nonce]; c != nil {
		return *c, nil
	}
	return domain.Charge{}, ErrUnknown
}

// Settlement is the nightly file listing money the PSP actually moved.
func (p *PSP) Settlement() string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"psp_ref", "payment_order_id", "amount_cents"})
	for _, c := range p.charges {
		if c.Status == "succeeded" {
			_ = w.Write([]string{c.Ref, c.Nonce, strconv.FormatInt(int64(c.Amount), 10)})
		}
	}
	w.Flush()
	return b.String()
}

// ChargeCount is the number of times money was moved.
func (p *PSP) ChargeCount() int { return len(p.charges) }

// Corrupt changes what the provider believes it charged. Together with Phantom
// it gives reconciliation something to find.
func (p *PSP) Corrupt(nonce string, delta domain.Cents) {
	if c := p.byNonce[nonce]; c != nil {
		c.Amount += delta
	}
}

// Phantom records a charge we never asked for.
func (p *PSP) Phantom(nonce string, amount domain.Cents) {
	p.charges = append(p.charges, &domain.Charge{Ref: "ch_999", Nonce: nonce, Amount: amount, Status: "succeeded"})
}
