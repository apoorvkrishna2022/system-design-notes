// Package dns is a pretend DNS plus DKIM-style signing. A sending server looks
// up the recipient domain's MX record to learn where to connect. A receiving
// server looks up the sender domain's public key to check a signature, proving
// the mail came from that domain and was not altered. (Real DKIM has its own
// canonicalisation rules. SPF, which checks the sending IP, cannot be shown when
// everything is 127.0.0.1.)
package dns

import (
	"crypto/ed25519"
	"errors"
	"strings"
	"sync"

	"prototypes/23-email-service/internal/mime"
)

type record struct {
	mx  string
	key ed25519.PublicKey
}

type DNS struct {
	mu      sync.RWMutex
	records map[string]record
}

func New() *DNS { return &DNS{records: map[string]record{}} }

func (d *DNS) Publish(domain, mx string, key ed25519.PublicKey) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.records[domain] = record{mx, key}
}

func (d *DNS) lookup(domain string) (record, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	r, ok := d.records[domain]
	if !ok {
		return r, errors.New("no MX record for " + domain)
	}
	return r, nil
}

func (d *DNS) MX(domain string) (string, error) {
	r, err := d.lookup(domain)
	return r.mx, err
}

func signedBytes(m mime.Message) []byte {
	var b strings.Builder
	for _, h := range []string{"Message-Id", "From", "To", "Subject"} {
		b.WriteString(mime.Header(m.Headers[h]) + "\n")
	}
	b.WriteString(strings.ReplaceAll(m.Body, "\r\n", "\n"))
	for _, a := range m.Attachments {
		b.WriteString("\n" + mime.FileName(a.Name) + " " + mime.Base64Encode(a.Data))
	}
	return []byte(b.String())
}

func Sign(m *mime.Message, key ed25519.PrivateKey) {
	m.Headers["DKIM-Signature"] = mime.Base64Encode(ed25519.Sign(key, signedBytes(*m)))
}

// Verify checks the signature against the key published by the From domain.
func (d *DNS) Verify(m mime.Message) bool {
	_, domain, _ := strings.Cut(m.Headers["From"], "@")
	r, err := d.lookup(domain)
	sig, err2 := mime.Base64Decode(m.Headers["DKIM-Signature"])
	return err == nil && err2 == nil && ed25519.Verify(r.key, signedBytes(m), sig)
}
