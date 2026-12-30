// Package demo holds the narrated scenarios and the wiring they share.
package demo

import (
	"prototypes/26-payment-system/internal/broker"
	"prototypes/26-payment-system/internal/psp"
	"prototypes/26-payment-system/internal/repository"
	"prototypes/26-payment-system/internal/service"
	"prototypes/26-payment-system/internal/sim"
)

// World is one fully wired system.
type World struct {
	Sim     *sim.Sim
	PSP     *psp.PSP
	Ledger  *repository.FileLedger
	Wallet  *repository.MemoryWallet
	Broker  *broker.Broker
	Service *service.Payments
	Secret  []byte
}

// NewWorld builds repositories, then services, and connects the fake provider.
func NewWorld(journalPath string, log func(string, ...any)) (*World, error) {
	ledger, err := repository.OpenFileLedger(journalPath)
	if err != nil {
		return nil, err
	}
	w := &World{Sim: &sim.Sim{}, Ledger: ledger, Wallet: repository.NewMemoryWallet(),
		Secret: []byte("whsec_demo_only_not_a_real_secret")}
	w.PSP = psp.NewPSP(w.Sim, w.Secret)
	w.Broker = broker.New(w.Sim, log)
	w.Service = service.New(service.Deps{
		Sim: w.Sim, Broker: w.Broker, Gateway: w.PSP,
		Orders: repository.NewMemoryOrders(), Ledger: ledger, Wallet: w.Wallet,
		Idempotency: repository.NewMemoryIdempotency(), Inbox: repository.NewMemoryInbox(),
		WebhookSecret: w.Secret, Log: log,
	})
	w.PSP.Deliver = func(header string, body []byte) {
		if err := w.Service.Webhook(header, body); err != nil {
			log("    webhook rejected: %v", err)
		}
	}
	return w, nil
}
