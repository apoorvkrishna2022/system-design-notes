// Package fix reads and writes FIX-style messages: "tag=value" fields ended by
// the SOH byte, framed as
//
//	8=FIX.4.2 | 9=<body length> | 35=<type> ... | 10=<checksum>
//
// BodyLength counts the bytes between tag 9 and tag 10; the checksum is the sum
// of all bytes before tag 10, modulo 256. Session logon, heartbeats and resend
// requests are not implemented.
package fix

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const soh = "\x01"

// ErrMalformed marks a message with bad framing, length or checksum.
var ErrMalformed = errors.New("fix: malformed message")

// Field is one tag=value pair.
type Field struct {
	Tag   int
	Value string
}

// Encode frames the fields (starting with tag 35).
func Encode(fields []Field) []byte {
	var body strings.Builder
	for _, f := range fields {
		fmt.Fprintf(&body, "%d=%s%s", f.Tag, strings.ReplaceAll(f.Value, soh, " "), soh)
	}
	msg := fmt.Sprintf("8=FIX.4.2%s9=%d%s%s", soh, body.Len(), soh, body.String())
	return fmt.Appendf(nil, "%s10=%03d%s", msg, checksum(msg), soh)
}

func checksum(s string) (sum int) {
	for i := range len(s) {
		sum += int(s[i])
	}
	return sum % 256
}

// Read consumes one message from the stream and returns its fields by tag.
func Read(r *bufio.Reader) (map[int]string, error) {
	field := func() (string, error) {
		s, err := r.ReadSlice(1) // bounded by the reader's buffer size
		return string(s), err
	}
	begin, err := field()
	if err != nil {
		return nil, err
	}
	length, err := field()
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(length, "9="), soh))
	if begin != "8=FIX.4.2"+soh || !strings.HasPrefix(length, "9=") || err != nil || n <= 0 || n > 4096 {
		return nil, ErrMalformed
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	trailer, err := field()
	if err != nil || trailer != fmt.Sprintf("10=%03d%s", checksum(begin+length+string(body)), soh) {
		return nil, ErrMalformed
	}
	out := map[int]string{}
	for _, kv := range strings.Split(strings.TrimSuffix(string(body), soh), soh) {
		k, v, ok := strings.Cut(kv, "=")
		tag, err := strconv.Atoi(k)
		if !ok || err != nil {
			return nil, ErrMalformed
		}
		out[tag] = v
	}
	return out, nil
}
