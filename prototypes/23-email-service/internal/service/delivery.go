package service

import (
	"fmt"
	"strings"

	"prototypes/23-email-service/internal/dns"
	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/mime"
	"prototypes/23-email-service/internal/smtp"
)

// Render turns a queued email back into wire format, fetching attachments from
// the blob store, and signs it.
func (m *Mail) Render(e domain.Email) ([]byte, error) {
	msg := mime.Message{Body: e.Body, Headers: map[string]string{
		"Message-Id": e.MessageID, "From": e.From, "To": strings.Join(e.To, ", "),
		"Subject": e.Subject, "In-Reply-To": e.InReplyTo, "References": strings.Join(e.References, " "),
	}}
	for _, ref := range e.Attachments {
		data, err := m.Blobs.Get(ref.Ref)
		if err != nil {
			return nil, err
		}
		msg.Attachments = append(msg.Attachments, mime.Part{Name: ref.Name, Data: data})
	}
	dns.Sign(&msg, m.SignKey)
	return msg.Format(), nil
}

// Deliver is the SMTP outgoing worker. A returned error means "retry later";
// nil means finished, either delivered or bounced.
func (m *Mail) Deliver(job domain.Outbound, attempt int) (err error) {
	defer func() {
		if m.OnAttempt != nil {
			m.OnAttempt(job, attempt, err)
		}
	}()
	giveUp := func(reason string) error {
		for _, to := range job.To {
			m.bounce(job.Email, to, reason)
		}
		return nil
	}
	addr, err := m.DNS.MX(domain.DomainOf(job.To[0]))
	if err != nil {
		return giveUp(err.Error())
	}
	raw, err := m.Render(job.Email)
	if err == nil {
		var rejected map[string]error
		rejected, err = m.SMTP.Send(addr, job.From, job.To, raw)
		if err == nil {
			for to, why := range rejected {
				m.bounce(job.Email, to, why.Error())
			}
		}
	}
	switch {
	case err == nil:
		return nil
	case smtp.Permanent(err):
		return giveUp(err.Error())
	case attempt >= m.MaxAttempts:
		return giveUp(fmt.Sprintf("gave up after %d attempts: %v", attempt, err))
	}
	return err
}

// bounce tells the sender their mail did not arrive.
func (m *Mail) bounce(orig domain.Email, to, reason string) {
	// Best effort: if the sender's own mailbox is down the notice is lost.
	_, _ = m.store(orig.From, domain.Email{
		MessageID: "<bounce-" + to + "-" + strings.TrimPrefix(orig.MessageID, "<"), InReplyTo: orig.MessageID,
		From: "mailer-daemon@" + m.Domain, To: []string{orig.From}, Folder: domain.Inbox,
		Subject: "Undelivered: " + orig.Subject, Body: "Could not deliver to " + to + ": " + reason,
	})
}
