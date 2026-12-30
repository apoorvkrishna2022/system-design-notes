package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrBadHeader    = errors.New("malformed signature header")
	ErrBadSignature = errors.New("signature mismatch")
	ErrStale        = errors.New("timestamp outside tolerance")
)

// mac signs "timestamp.body". Including the timestamp stops an attacker from
// refreshing the date on a captured request.
func mac(secret, ts string, body []byte) []byte {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(ts + "."))
	h.Write(body)
	return h.Sum(nil)
}

// Sign builds "t=...,v1=..." with one v1 per secret, so that during a secret
// rotation receivers holding either the old or new secret accept it.
func Sign(body []byte, at time.Time, secrets ...string) string {
	ts := strconv.FormatInt(at.Unix(), 10)
	header := "t=" + ts
	for _, s := range secrets {
		header += ",v1=" + hex.EncodeToString(mac(s, ts, body))
	}
	return header
}

// Verify checks the RAW received bytes; re-encoding parsed JSON would change them.
func Verify(header string, body []byte, secret string, now time.Time, tolerance time.Duration) error {
	var ts string
	var sigs [][]byte
	for _, field := range strings.Split(header, ",") {
		k, v, _ := strings.Cut(field, "=")
		switch k {
		case "t":
			ts = v
		case "v1":
			if b, err := hex.DecodeString(v); err == nil {
				sigs = append(sigs, b)
			}
		}
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || len(sigs) == 0 {
		return ErrBadHeader
	}
	want := mac(secret, ts, body)
	for _, s := range sigs {
		if hmac.Equal(s, want) { // constant time: leaks nothing about the prefix
			if age := now.Sub(time.Unix(sec, 0)); age > tolerance || age < -tolerance {
				return ErrStale
			}
			return nil
		}
	}
	return ErrBadSignature
}
