package service

import (
	"crypto/md5"
	"encoding/binary"
	"strings"

	"prototypes/08-url-shortener/internal/base62"
	"prototypes/08-url-shortener/internal/bloom"
	"prototypes/08-url-shortener/internal/hashfn"
	"prototypes/08-url-shortener/internal/repository"
)

// --- The alternative strategy: hash + collision resolution ---

// HashShortener derives the code from the URL itself, so it needs no ID
// generator, but must check whether each candidate code is already taken.
type HashShortener struct {
	table     repository.CodeTable
	bloom     *bloom.Filter // nil disables the filter
	Length    int
	Hash      func(string) uint64
	DBLookups int
	Collision int
}

func NewHashShortener(table repository.CodeTable, length int, filter *bloom.Filter) *HashShortener {
	return &HashShortener{table: table, bloom: filter, Length: length,
		Hash: func(s string) uint64 { return uint64(hashfn.CRC32([]byte(s))) }}
}

// MD5Hash shows that a stronger hash does not remove the collision problem:
// cutting any hash to a few characters leaves few possible values. MD5 comes
// from crypto/md5 because hand-rolled cryptography teaches bad habits.
func MD5Hash(s string) uint64 {
	sum := md5.Sum([]byte(s))
	return binary.BigEndian.Uint64(sum[:8])
}

func (h *HashShortener) Shorten(longURL string) string {
	space := uint64(1)
	for i := 0; i < h.Length; i++ {
		space *= 62
	}
	input := longURL
	for {
		code := base62.Encode(h.Hash(input) % space)
		code = strings.Repeat("0", h.Length-len(code)) + code // fixed length
		taken := false
		if h.bloom == nil || h.bloom.MayContain(code) {
			h.DBLookups++
			existing, ok := h.table.Get(code)
			if ok && existing == longURL {
				return code
			}
			taken = ok
		}
		if !taken {
			h.table.Put(code, longURL)
			if h.bloom != nil {
				h.bloom.Add(code)
			}
			return code
		}
		h.Collision++
		input += "#salt" // the chapter's "append a predefined string"
	}
}
