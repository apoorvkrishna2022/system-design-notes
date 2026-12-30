// Package mime is the message format on the wire: "Header: value" lines, a blank
// line, then the body; attachments split the body into parts separated by a
// boundary string. (A minimal subset of the real rules.)
package mime

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
)

type Part struct {
	Name string
	Data []byte
}

type Message struct {
	Headers     map[string]string
	Body        string
	Attachments []Part
}

// Header removes line breaks: otherwise a subject such as "hi\r\nBcc: x" would
// inject extra headers.
func Header(v string) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return ' '
		}
		return r
	}, v)
}

// FileName is the form of an attachment name that survives the trip: a ";"
// would end the header parameter.
func FileName(name string) string { return strings.ReplaceAll(Header(name), ";", "_") }

var order = []string{"Message-Id", "From", "To", "Subject", "In-Reply-To", "References", "DKIM-Signature"}

func (m Message) Format() []byte {
	var b strings.Builder
	for _, h := range order {
		if v := m.Headers[h]; v != "" {
			fmt.Fprintf(&b, "%s: %s\r\n", h, Header(v))
		}
	}
	text := strings.ReplaceAll(strings.ReplaceAll(m.Body, "\r\n", "\n"), "\n", "\r\n")
	if len(m.Attachments) == 0 {
		b.WriteString("\r\n" + text)
		return []byte(b.String())
	}
	boundary := "b-" + rand.Text()
	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=%s\r\n\r\n--%s\r\n\r\n%s", boundary, boundary, text)
	for _, a := range m.Attachments {
		fmt.Fprintf(&b, "\r\n--%s\r\nContent-Disposition: attachment; filename=%s\r\n\r\n", boundary,
			FileName(a.Name))
		enc := Base64Encode(a.Data)
		for len(enc) > 76 { // mail lines are limited in length
			b.WriteString(enc[:76] + "\r\n")
			enc = enc[76:]
		}
		b.WriteString(enc)
	}
	fmt.Fprintf(&b, "\r\n--%s--", boundary)
	return []byte(b.String())
}

func Parse(raw []byte) (Message, error) {
	m := Message{Headers: map[string]string{}}
	head, body, ok := strings.Cut(string(raw), "\r\n\r\n")
	if !ok {
		return m, errors.New("no header/body separator")
	}
	for _, line := range strings.Split(head, "\r\n") {
		name, val, ok := strings.Cut(line, ": ")
		if !ok {
			return m, fmt.Errorf("bad header line %q", line)
		}
		m.Headers[name] = val
	}
	_, boundary, multi := strings.Cut(m.Headers["Content-Type"], "boundary=")
	if !multi {
		m.Body = strings.ReplaceAll(body, "\r\n", "\n")
		return m, nil
	}
	parts := strings.Split("\r\n"+body, "\r\n--"+boundary)
	if len(parts) < 3 {
		return m, errors.New("bad multipart body")
	}
	// parts[0] is before the first boundary and the last one follows "--".
	m.Body = strings.ReplaceAll(strings.TrimPrefix(parts[1], "\r\n\r\n"), "\r\n", "\n")
	for _, part := range parts[2 : len(parts)-1] {
		phead, pbody, _ := strings.Cut(strings.TrimPrefix(part, "\r\n"), "\r\n\r\n")
		_, name, _ := strings.Cut(phead, "filename=")
		data, err := Base64Decode(pbody)
		if err != nil {
			return m, err
		}
		m.Attachments = append(m.Attachments, Part{name, data})
	}
	return m, nil
}
