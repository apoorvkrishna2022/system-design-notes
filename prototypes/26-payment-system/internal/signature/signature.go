// Package signature authenticates webhooks: the sender computes HMAC-SHA256 over
// "timestamp.body" with a shared secret. The receiver recomputes it over the raw
// bytes, compares in constant time, and rejects old timestamps so that a
// captured request cannot be replayed later.
package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const tolerance = 5 * time.Minute

// ErrBad is returned for a forged, altered or stale signature.
var ErrBad = errors.New("webhook signature invalid or expired")

// Sign returns the header "t=<seconds>,v1=<hex mac>".
func Sign(secret, body []byte, at time.Duration) string {
	ts := int64(at / time.Second)
	return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(mac(secret, ts, body)))
}

func mac(secret []byte, ts int64, body []byte) []byte {
	h := hmac.New(sha256.New, secret)
	fmt.Fprintf(h, "%d.", ts)
	h.Write(body)
	return h.Sum(nil)
}

// Verify checks a header produced by Sign.
func Verify(secret, body []byte, header string, now time.Duration) error {
	tPart, vPart, ok := strings.Cut(header, ",")
	ts, err := strconv.ParseInt(strings.TrimPrefix(tPart, "t="), 10, 64)
	sig, err2 := hex.DecodeString(strings.TrimPrefix(vPart, "v1="))
	if !ok || err != nil || err2 != nil || !hmac.Equal(sig, mac(secret, ts, body)) {
		return ErrBad
	}
	age := now - time.Duration(ts)*time.Second
	if age > tolerance || age < -tolerance {
		return ErrBad
	}
	return nil
}
