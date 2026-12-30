package base62

// Base62 conversion (chapter 8, "Base 62 Conversion").
//
// A number is written in base 62 using 0-9, a-z, A-Z. The mapping is a
// bijection: every ID has exactly one code and every code exactly one ID, so
// two different IDs can never collide. The price is that we need something
// that hands out unique IDs (see idgen.go).

import (
	"errors"
	"math/bits"
)

// Alphabet lists the 62 digits in value order.
const Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Space7 is 62^7, the number of distinct codes of at most 7 characters.
const Space7 uint64 = 3521614606208

// Encode writes n in base 62, most significant digit first.
func Encode(n uint64) string {
	var buf [11]byte // 62^11 > 2^64
	i := len(buf)
	for {
		i--
		buf[i] = Alphabet[n%62]
		n /= 62
		if n == 0 {
			return string(buf[i:])
		}
	}
}

// Decode is the inverse of Encode.
func Decode(s string) (uint64, error) {
	if s == "" {
		return 0, errors.New("empty code")
	}
	var n uint64
	for _, c := range []byte(s) {
		var d uint64
		switch {
		case c >= '0' && c <= '9':
			d = uint64(c - '0')
		case c >= 'a' && c <= 'z':
			d = uint64(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			d = uint64(c-'A') + 36
		default:
			return 0, errors.New("not a base62 character")
		}
		hi, lo := bits.Mul64(n, 62)
		if hi != 0 || lo+d < lo {
			return 0, errors.New("code overflows 64 bits")
		}
		n = lo + d
	}
	return n, nil
}

// Scramble hides the order of sequential IDs, the "security concern" the
// chapter raises: with plain base62, whoever gets code "1C9" can guess "1CA".
//
// Multiplying by a number that shares no factor with 62^7 (= 2^7 * 31^7),
// modulo 62^7, is a permutation of [0, 62^7): still collision free, but
// neighbouring IDs land far apart. This is obfuscation, NOT encryption; a
// determined attacker can recover the multiplier. Private links need random,
// unguessable tokens from crypto/rand.
const scrambleMul uint64 = 2176477521929 // odd and not a multiple of 31

// Scramble maps an ID below 62^7 to another one, one to one.
func Scramble(id uint64) uint64 {
	// The product needs up to 84 bits, so keep all 128 and then reduce.
	hi, lo := bits.Mul64(id%Space7, scrambleMul)
	return bits.Rem64(hi, lo, Space7)
}
