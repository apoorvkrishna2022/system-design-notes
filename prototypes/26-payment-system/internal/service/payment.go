// Package service holds the business logic. It depends on repository interfaces
// that are injected through New; it never knows how anything is stored.
package service

import (
	"encoding/json"
	"errors"
	"time"

	"prototypes/26-payment-system/internal/broker"
	"prototypes/26-payment-system/internal/domain"
	"prototypes/26-payment-system/internal/repository"
	"prototypes/26-payment-system/internal/signature"
	"prototypes/26-payment-system/internal/sim"
)

const feeBps = 290 // platform fee, 2.9%

// Gateway is what we need from a payment provider.
type Gateway interface {
	Register(nonce, card string, amount domain.Cents) (token string)
	Charge(token string) (domain.Charge, error)
	Status(nonce string) (domain.Charge, error)
}

// Deps are everything the payment service is built from.
type Deps struct {
	Sim           *sim.Sim
	Broker        *broker.Broker
	Gateway       Gateway
	Orders        repository.OrderRepository
	Ledger        repository.LedgerRepository
	Wallet        repository.WalletRepository
	Idempotency   repository.IdempotencyRepository
	Inbox         repository.EventInbox
	WebhookSecret []byte
	Log           func(string, ...any)
}

// Payments is the payment service plus executor.
type Payments struct{ Deps }

// New wires the queue consumers: one executor, and ledger and wallet as two
// independent receivers of "payment succeeded".
func New(d Deps) *Payments {
	p := &Payments{d}
	d.Broker.Subscribe("payment.execute", "executor", p.execute)
	d.Broker.Subscribe("payment.succeeded", "ledger", p.recordLedger)
	d.Broker.Subscribe("payment.succeeded", "wallet", p.recordWallet)
	return p
}

// Create handles POST /v1/payments and returns an HTTP-like status and body.
func (p *Payments) Create(key string, raw []byte) (int, []byte) {
	if key == "" {
		return 400, errorBody(errors.New("Idempotency-Key header is required"))
	}
	replay, status, err := p.Idempotency.Begin(key, raw)
	switch {
	case errors.Is(err, domain.ErrKeyInFlight):
		return 409, errorBody(err)
	case err != nil:
		return 422, errorBody(err)
	case replay != nil:
		return status, replay
	}
	status, body := p.accept(raw)
	p.Idempotency.Finish(key, status, body)
	return status, body
}

func errorBody(err error) []byte {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return b
}

func (p *Payments) accept(raw []byte) (int, []byte) {
	var req domain.PaymentRequest
	if err := json.Unmarshal(raw, &req); err != nil || req.CheckoutID == "" || len(req.Orders) == 0 {
		return 400, errorBody(errors.New("need checkout_id and payment_orders"))
	}
	var rows []domain.Order
	ids := []string{}
	for _, o := range req.Orders {
		amount, err := domain.ParseAmount(o.Amount)
		if err != nil {
			return 400, errorBody(err)
		}
		if o.ID == "" || o.Seller == "" || o.Currency != "USD" {
			return 400, errorBody(errors.New("each order needs id, seller_account and currency USD"))
		}
		ids = append(ids, o.ID)
		rows = append(rows, domain.Order{ID: o.ID, CheckoutID: req.CheckoutID, Seller: o.Seller, Amount: amount,
			Currency: o.Currency, Card: req.CardToken, Status: domain.NotStarted, CreatedAt: p.Sim.Now()})
	}
	if err := p.Orders.Create(req.CheckoutID, rows); err != nil {
		return 409, errorBody(err)
	}
	for _, id := range ids {
		p.Broker.Publish("payment.execute", id)
	}
	b, _ := json.Marshal(map[string]any{"checkout_id": req.CheckoutID, "accepted": ids})
	return 202, b
}

// execute calls the provider. Returning an error means "retry me".
func (p *Payments) execute(id string) error {
	o, ok := p.Orders.Get(id)
	if !ok {
		return broker.ErrTerminal
	}
	if o.Final() {
		return nil // already settled, e.g. by a webhook that beat the retry
	}
	o.Status = domain.Executing
	if o.Token == "" {
		o.Token = p.Gateway.Register(o.ID, o.Card, o.Amount)
	}
	p.Orders.Save(o)
	c, err := p.Gateway.Charge(o.Token) // same token every retry, so the PSP can dedupe
	if err != nil {
		return err
	}
	p.settle(id, c.Status)
	return nil
}

// settle applies a provider outcome. Final states never change again, which
// makes it safe to call from the executor, webhook, polling and reconciliation.
func (p *Payments) settle(id, pspStatus string) {
	o, ok := p.Orders.Get(id)
	if !ok || o.Final() {
		return
	}
	switch pspStatus {
	case "succeeded":
		o.Status = domain.Success
	case "failed":
		o.Status = domain.Failed
	default:
		return // pending: wait
	}
	p.Orders.Save(o)
	p.Log("    order %s -> %s", o.ID, o.Status)
	if o.Status == domain.Success {
		p.Broker.Publish("payment.succeeded", o.ID)
	}
}

func (p *Payments) recordLedger(id string) error {
	o, _ := p.Orders.Get(id)
	fee := domain.Fee(o.Amount, feeBps)
	err := p.Ledger.Append(domain.Txn{ID: "payin:" + id, Ref: id, Kind: "payin", Entries: []domain.Entry{
		{Account: "psp_clearing", Amount: o.Amount},
		{Account: domain.MerchantAccount(o.Seller), Amount: -(o.Amount - fee)},
		{Account: "platform_fees", Amount: -fee},
	}})
	if err != nil && !errors.Is(err, domain.ErrDuplicate) {
		return err
	}
	o, _ = p.Orders.Get(id)
	o.LedgerUpdated = true
	p.Orders.Save(o)
	return nil
}

func (p *Payments) recordWallet(id string) error {
	o, _ := p.Orders.Get(id)
	if err := p.Wallet.Apply("payin:"+id, o.Seller, o.Amount-domain.Fee(o.Amount, feeBps)); err != nil {
		return err
	}
	o, _ = p.Orders.Get(id)
	o.WalletUpdated = true
	p.Orders.Save(o)
	return nil
}

// Webhook verifies and applies a provider notification.
func (p *Payments) Webhook(header string, body []byte) error {
	if err := signature.Verify(p.WebhookSecret, body, header, p.Sim.Now()); err != nil {
		return err
	}
	var ev domain.WebhookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	if p.Inbox.Seen(ev.ID) {
		p.Log("    duplicate webhook %s ignored", ev.ID)
		return nil
	}
	if _, ok := p.Orders.Get(ev.OrderID); !ok {
		return domain.ErrNotFound
	}
	p.settle(ev.OrderID, ev.Status)
	p.Inbox.Mark(ev.ID)
	return nil
}

// PollStuck is the background job for orders that stayed EXECUTING too long: it
// asks the provider for the truth and returns the ids it looked at (alerts).
func (p *Payments) PollStuck(olderThan time.Duration) (stuck []string) {
	for _, o := range p.Orders.List() {
		if o.Status != domain.Executing || p.Sim.Now()-o.CreatedAt < olderThan {
			continue
		}
		stuck = append(stuck, o.ID)
		if c, err := p.Gateway.Status(o.ID); err == nil {
			p.settle(o.ID, c.Status)
		}
	}
	return
}

// Done is payment_events.is_payment_done.
func (p *Payments) Done(checkoutID string) bool {
	orders := p.Orders.ByCheckout(checkoutID)
	for _, o := range orders {
		if o.Status != domain.Success {
			return false
		}
	}
	return len(orders) > 0
}
