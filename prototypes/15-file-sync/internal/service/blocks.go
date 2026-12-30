// Package service is the business logic; it sees only repository interfaces.
package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"prototypes/15-file-sync/internal/compress"
	"prototypes/15-file-sync/internal/domain"
	"prototypes/15-file-sync/internal/repository"
)

// MaxBlock is the largest plaintext block accepted.
const MaxBlock = 64 << 10

// HashBlock names a block by its content (SHA-256), which is what makes
// deduplication and delta sync possible.
func HashBlock(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// BlockServer verifies, encrypts and stores blocks. Deduplication is per
// account: blocks of different users never share storage, so nobody can probe
// whether another user already has a given file.
type BlockServer struct {
	Repo   repository.BlockRepository
	Master []byte // stands for a key management service
}

func blockKey(account, hash string) string { return account + "/" + hash }

// aead builds AES-256-GCM with a key derived per account.
func (s BlockServer) aead(account string) (cipher.AEAD, error) {
	m := hmac.New(sha256.New, s.Master)
	m.Write([]byte(account))
	block, err := aes.NewCipher(m.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s BlockServer) Has(account, hash string) bool { return s.Repo.Has(blockKey(account, hash)) }

// Put takes a compressed frame. It decompresses to check that the content
// really has the claimed hash (never trust the client), then encrypts the
// compressed frame. Compression must come first: ciphertext does not compress.
func (s BlockServer) Put(account, hash string, frame []byte) error {
	plain, err := compress.Decompress(frame, MaxBlock)
	if err != nil {
		return err
	}
	if HashBlock(plain) != hash {
		return domain.ErrCorrupt
	}
	key := blockKey(account, hash)
	if s.Repo.Has(key) {
		return nil // duplicate: stored once
	}
	a, err := s.aead(account)
	if err != nil {
		return err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	// The key is authenticated too, so blocks cannot be swapped on disk.
	return s.Repo.Put(key, a.Seal(nonce, nonce, frame, []byte(key)))
}

// Get returns the compressed frame, still to be decompressed by the client.
func (s BlockServer) Get(account, hash string) ([]byte, error) {
	key := blockKey(account, hash)
	sealed, err := s.Repo.Get(key)
	if err != nil {
		return nil, err
	}
	a, err := s.aead(account)
	if err != nil {
		return nil, err
	}
	n := a.NonceSize()
	if len(sealed) < n {
		return nil, domain.ErrCorrupt
	}
	frame, err := a.Open(nil, sealed[:n], sealed[n:], []byte(key))
	if err != nil {
		return nil, domain.ErrCorrupt
	}
	return frame, nil
}
