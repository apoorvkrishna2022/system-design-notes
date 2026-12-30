// Package transport exposes the services over HTTP. No business logic here.
package transport

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

const clockSkew = 5 * time.Minute

// Auth checks AppKey / AppSecret signatures.
//
// The AppKey says who is calling and travels in the clear. The AppSecret never
// travels: the caller uses it to compute an HMAC over the timestamp and the
// request body, and the server recomputes it. A thief who sees one request
// cannot change the body, and after the time window cannot replay it either
// (inside the window, the event id dedup catches the replay).
type Auth struct {
	Secrets map[string]string // app key -> app secret
	Now     func() time.Time
}

// Sign computes the signature a client must send.
func Sign(secret string, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks one request.
func (a *Auth) Verify(appKey, timestamp, signature string, body []byte) error {
	secret, ok := a.Secrets[appKey]
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if !ok || err != nil {
		return errors.New("unknown app key or bad timestamp")
	}
	if age := a.Now().Sub(time.Unix(ts, 0)); age > clockSkew || age < -clockSkew {
		return errors.New("request too old (possible replay)")
	}
	// hmac.Equal takes the same time however many bytes match, so an attacker
	// cannot guess a signature byte by byte from response times.
	if !hmac.Equal([]byte(Sign(secret, ts, body)), []byte(signature)) {
		return errors.New("bad signature")
	}
	return nil
}
