// Package base62 turns integers into short URL-safe strings.
package base62

import (
	"errors"
	"math"
)

const base62 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// Encode makes a short URL-safe string (at most 11 characters for an
// int64). The alphabet is in ASCII order, so equal-length strings sort like the
// numbers they stand for. Input must not be negative.
func Encode(n int64) string {
	var buf [11]byte
	i := len(buf)
	for {
		i--
		buf[i] = base62[n%62]
		if n /= 62; n == 0 {
			return string(buf[i:])
		}
	}
}

// Decode reverses Encode.
func Decode(s string) (int64, error) {
	var n int64
	for _, c := range []byte(s) {
		var d int64
		switch {
		case c >= '0' && c <= '9':
			d = int64(c - '0')
		case c >= 'A' && c <= 'Z':
			d = int64(c-'A') + 10
		case c >= 'a' && c <= 'z':
			d = int64(c-'a') + 36
		default:
			return 0, errors.New("invalid base62 character")
		}
		if n > (math.MaxInt64-d)/62 {
			return 0, errors.New("base62 value overflows int64")
		}
		n = n*62 + d
	}
	return n, nil
}
