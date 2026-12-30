// Package service holds the business logic of one mail provider. It sees storage
// only through the repository interfaces.
package service

import (
	"crypto/ed25519"
	"errors"

	"prototypes/23-email-service/internal/dns"
	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/filter"
	"prototypes/23-email-service/internal/repository"
)

// Outbox queues mail for other domains.
type Outbox interface {
	Enqueue(id string, job domain.Outbound) error
}

// Sender speaks to another mail server.
type Sender interface {
	Send(addr, from string, to []string, raw []byte) (rejected map[string]error, err error)
}

// Publisher pushes events to connected clients.
type Publisher interface {
	Publish(user string, e domain.Event)
}

// Deps are injected by main (and by tests).
type Deps struct {
	Domain      string
	Users       []string // local parts
	Mail        repository.MailRepository
	Blobs       repository.BlobRepository
	Search      *Indexer
	Events      Publisher
	Outbox      Outbox
	SMTP        Sender
	DNS         *dns.DNS
	SignKey     ed25519.PrivateKey
	MaxAttempts int // give up on a queued message after this many tries
}

type Mail struct {
	Deps
	users map[string]bool
	spam  *filter.Spam
	virus *filter.Scanner
	limit *filter.RateLimiter

	OnAttempt func(job domain.Outbound, attempt int, err error) // observes deliveries
}

func New(d Deps) *Mail {
	m := &Mail{Deps: d, users: map[string]bool{}, spam: filter.NewSpam(),
		virus: filter.NewScanner(filter.FakeVirus), limit: filter.NewRateLimiter(1, maxRecipients)}
	for _, u := range d.Users {
		m.users[u+"@"+d.Domain] = true
	}
	return m
}

// HasUser reports whether the address is one of ours.
func (m *Mail) HasUser(addr string) bool { return m.users[addr] }

// store files an email into one mailbox: thread it, save it, index, notify.
func (m *Mail) store(user string, e domain.Email) (domain.Email, error) {
	// Conversation threading: join the thread of any message this one refers to.
	for _, ref := range append([]string{e.InReplyTo}, e.References...) {
		if ref == "" {
			continue
		}
		parent, err := m.Mail.FindByMessageID(user, ref)
		if err == nil {
			e.ThreadID = parent.ThreadID
			break
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return e, err
		}
	}
	saved, duplicate, err := m.Mail.Add(user, e)
	if err != nil || duplicate {
		return saved, err
	}
	m.Search.Enqueue(user, saved, false)
	if !saved.Outgoing {
		m.Events.Publish(user, domain.Event{Type: "new_email", EmailID: saved.ID, Folder: saved.Folder, From: saved.From, Subject: saved.Subject})
	}
	return saved, nil
}
