package service

import (
	"crypto/rand"
	"fmt"
	"strings"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/mime"
	"prototypes/23-email-service/internal/smtp"
	"prototypes/23-email-service/internal/timeid"
)

// maxRecipients equals the rate limiter's burst: a larger send could never pass.
const maxRecipients = 20

// Send is the web server's part of the sending flow: validate, rate limit, check
// for malware, save attachments, store the Sent copy, then deliver locally (same
// domain) or queue for the SMTP workers.
func (m *Mail) Send(dr domain.Draft) (domain.Email, error) {
	var none domain.Email
	if !m.HasUser(dr.From) {
		return none, fmt.Errorf("%w: unknown sender", domain.ErrRejected)
	}
	size := len(dr.Body) + len(dr.Subject)
	for _, a := range dr.Attachments {
		size += len(a.Data) * 4 / 3
	}
	if len(dr.To) == 0 || len(dr.To) > maxRecipients || size > smtp.MaxMessage-4096 {
		return none, fmt.Errorf("%w: need 1-%d recipients and at most 1MB", domain.ErrRejected, maxRecipients)
	}
	for _, to := range dr.To {
		if strings.ContainsAny(to, " \r\n<>,") || domain.DomainOf(to) == "" {
			return none, fmt.Errorf("%w: bad address %q", domain.ErrRejected, to)
		}
	}
	if !m.limit.Allow(dr.From, len(dr.To)) {
		return none, domain.ErrRateLimited
	}
	// Never let our own users send malware: it ruins our IP reputation.
	var files []mime.Part
	for _, a := range dr.Attachments {
		files = append(files, mime.Part{Name: a.Name, Data: a.Data})
	}
	if sig := m.scan(dr.Body, files); sig != "" {
		return none, fmt.Errorf("%w: virus %s", domain.ErrRejected, sig)
	}
	e := domain.Email{MessageID: "<" + rand.Text() + "@" + m.Domain + ">", From: dr.From, To: dr.To,
		Subject: mime.Header(dr.Subject), Body: dr.Body, InReplyTo: mime.Header(dr.InReplyTo),
		Folder: domain.Sent, Read: true, Outgoing: true}
	if e.InReplyTo != "" {
		e.References = []string{e.InReplyTo}
	}
	var err error
	if e.Attachments, err = m.saveAttachments(files); err != nil {
		return none, err
	}
	sent, err := m.store(dr.From, e)
	if err != nil {
		return none, err
	}

	remote := map[string][]string{}
	for _, to := range dr.To {
		switch {
		case domain.DomainOf(to) != m.Domain:
			remote[domain.DomainOf(to)] = append(remote[domain.DomainOf(to)], to)
		case !m.HasUser(to):
			m.bounce(sent, to, "550 no such user")
		default: // short circuit: no SMTP, but still spam filtered
			if err := m.receive(to, sent, m.verdict(sent, true)); err != nil {
				return sent, err
			}
		}
	}
	for _, rcpts := range remote {
		if err := m.Outbox.Enqueue(timeid.New(), domain.Outbound{From: dr.From, To: rcpts, Email: sent}); err != nil {
			return sent, err
		}
	}
	return sent, nil
}

func (m *Mail) saveAttachments(files []mime.Part) ([]domain.AttachmentRef, error) {
	var out []domain.AttachmentRef
	for _, a := range files {
		ref, err := m.Blobs.Put(a.Data)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.AttachmentRef{Name: mime.Header(a.Name), Ref: ref, Size: len(a.Data)})
	}
	return out, nil
}

func (m *Mail) scan(body string, files []mime.Part) string {
	if sig := m.virus.Scan([]byte(body)); sig != "" {
		return sig
	}
	for _, a := range files {
		if sig := m.virus.Scan(a.Data); sig != "" {
			return sig
		}
	}
	return ""
}
