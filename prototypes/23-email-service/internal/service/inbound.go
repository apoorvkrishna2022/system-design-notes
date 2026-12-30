package service

import (
	"fmt"
	"strings"

	"prototypes/23-email-service/internal/domain"
	"prototypes/23-email-service/internal/mime"
	"prototypes/23-email-service/internal/smtp"
)

// The receiving flow. *Mail is the smtp.Receiver behind the SMTP server.

// CheckRecipient is the acceptance policy: refuse unknown users up front.
func (m *Mail) CheckRecipient(addr string) error {
	if !m.HasUser(addr) {
		return &smtp.Error{Code: 550, Msg: "no such user"}
	}
	return nil
}

// Accept is the mail processing worker. The server answers 250 only after this
// returns nil: from then on the mail is our responsibility.
func (m *Mail) Accept(rcpts []string, raw []byte) error {
	msg, err := mime.Parse(raw)
	if err != nil || msg.Headers["Message-Id"] == "" {
		return &smtp.Error{Code: 554, Msg: "malformed message"}
	}
	if m.scan(msg.Body, msg.Attachments) != "" {
		return &smtp.Error{Code: 554, Msg: "virus detected"}
	}
	e := domain.Email{MessageID: msg.Headers["Message-Id"], InReplyTo: msg.Headers["In-Reply-To"],
		References: strings.Fields(msg.Headers["References"]), From: msg.Headers["From"],
		To: strings.Split(msg.Headers["To"], ", "), Subject: msg.Headers["Subject"], Body: msg.Body}
	if e.Attachments, err = m.saveAttachments(msg.Attachments); err != nil {
		return err
	}
	verdict := m.verdict(e, m.DNS.Verify(msg))
	for _, to := range rcpts {
		if err := m.receive(to, e, verdict); err != nil {
			return err // 451: the sender retries; dedup protects the others
		}
	}
	return nil
}

// verdict classifies incoming mail; "" means inbox.
func (m *Mail) verdict(e domain.Email, authentic bool) string {
	if !authentic {
		return "failed sender authentication"
	}
	if p := m.spam.Score(e.Subject + " " + e.Body); p > 0.9 {
		return fmt.Sprintf("spam score %.2f", p)
	}
	return ""
}

// receive puts an incoming email in one user's inbox or junk folder.
func (m *Mail) receive(user string, e domain.Email, verdict string) error {
	e.ID, e.ThreadID = "", ""
	e.Folder, e.Read, e.Outgoing, e.Verdict = domain.Inbox, false, false, verdict
	if verdict != "" {
		e.Folder = domain.Junk
	}
	_, err := m.store(user, e)
	return err
}
