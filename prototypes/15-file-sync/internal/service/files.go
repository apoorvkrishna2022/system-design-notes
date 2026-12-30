package service

import (
	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/compress"
	"prototypes/15-file-sync/internal/domain"
)

// Whole-file operations for clients that cannot split files themselves (a web
// browser, curl). The server does the block work on their behalf.

// PutFile splits data, stores the blocks it lacks and commits a new version.
func (s *Sync) PutFile(user, device string, ref domain.Ref, base int, data []byte, split chunker.Splitter) (v domain.Version, blocks, sent int, err error) {
	u := domain.Upload{User: user, Device: device, Ref: ref, Base: base, Size: len(data)}
	byHash := map[string][]byte{}
	for _, b := range split.Split(data) {
		h := HashBlock(b)
		u.Blocks = append(u.Blocks, h)
		byHash[h] = b
	}
	id, missing, err := s.Begin(u)
	if err != nil {
		return v, 0, 0, err
	}
	for _, h := range missing {
		if err := s.PutBlock(id, user, h, compress.Compress(byHash[h])); err != nil {
			return v, 0, 0, err
		}
	}
	v, err = s.Commit(id, user)
	return v, len(u.Blocks), len(missing), err
}

// ReadFile reassembles revision n (0 = latest) from its blocks.
func (s *Sync) ReadFile(user string, ref domain.Ref, n int) ([]byte, domain.Version, error) {
	v, err := s.Version(user, ref, n)
	if err != nil {
		return nil, v, err
	}
	if v.Deleted {
		return nil, v, domain.ErrNotFound
	}
	data := make([]byte, 0, v.Size)
	for _, h := range v.Blocks {
		frame, err := s.Block(user, ref, h)
		if err != nil {
			return nil, v, err
		}
		b, err := compress.Decompress(frame, MaxBlock)
		if err != nil {
			return nil, v, err
		}
		data = append(data, b...)
	}
	return data, v, nil
}
