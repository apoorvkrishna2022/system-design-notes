// Package presign makes pre-signed URLs: the client sends bytes straight to
// storage without the API server relaying them and without holding any
// credentials. The API server signs "what you may do" with a secret storage
// also knows: HMAC(secret, method + path + size limit + expiry). Storage
// recomputes it; changing any signed field breaks it.
package presign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

type Signer struct {
	Secret []byte
	Now    func() time.Time
}

var (
	ErrSignature = errors.New("invalid signature")
	ErrExpired   = errors.New("URL expired")
)

func (s Signer) mac(method, path string, maxSize, expiry int64) string {
	h := hmac.New(sha256.New, s.Secret)
	fmt.Fprintf(h, "%s\n%s\n%d\n%d", method, path, maxSize, expiry)
	return hex.EncodeToString(h.Sum(nil))
}

func (s Signer) Sign(method, path string, maxSize int64, ttl time.Duration) string {
	exp := s.Now().Add(ttl).Unix()
	q := url.Values{}
	q.Set("max", strconv.FormatInt(maxSize, 10))
	q.Set("expires", strconv.FormatInt(exp, 10))
	q.Set("sig", s.mac(method, path, maxSize, exp))
	return path + "?" + q.Encode()
}

// Verify checks signature first, then expiry.
func (s Signer) Verify(method, path string, q url.Values) error {
	maxSize, err1 := strconv.ParseInt(q.Get("max"), 10, 64)
	exp, err2 := strconv.ParseInt(q.Get("expires"), 10, 64)
	if err1 != nil || err2 != nil || !hmac.Equal([]byte(q.Get("sig")), []byte(s.mac(method, path, maxSize, exp))) {
		return ErrSignature
	}
	if s.Now().Unix() > exp {
		return ErrExpired
	}
	return nil
}
