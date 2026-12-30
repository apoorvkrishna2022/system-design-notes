package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"sync"

	"prototypes/15-file-sync/internal/domain"
	"prototypes/15-file-sync/internal/notify"
	"prototypes/15-file-sync/internal/repository"
)

type pendingUpload struct {
	domain.Upload
	// have holds the blocks this uploader is entitled to put in the file: ones
	// it uploaded, ones already in the file, and (owner only) ones in the
	// owner's account. Without this, a user with write access to ONE shared
	// file could commit the hash of a private block and then download it.
	have map[string]bool
}

// Sync is the API server: metadata, permissions, versions and notifications.
type Sync struct {
	meta   repository.MetadataRepository
	Blocks BlockServer
	hub    *notify.Hub

	mu      sync.Mutex
	pending map[string]*pendingUpload
}

func New(meta repository.MetadataRepository, blocks BlockServer, hub *notify.Hub) *Sync {
	return &Sync{meta: meta, Blocks: blocks, hub: hub, pending: map[string]*pendingUpload{}}
}

func (s *Sync) canWrite(ref domain.Ref, user string) error {
	if _, w := s.meta.Access(ref, user); !w {
		return domain.ErrForbidden
	}
	return nil
}

// Begin records the upload as PENDING (invisible to other devices) and answers
// which blocks the server does not have. Only those need to be sent: this one
// answer provides delta sync, deduplication and resume after a dropped upload.
func (s *Sync) Begin(u domain.Upload) (id string, missing []string, err error) {
	if err := s.canWrite(u.Ref, u.User); err != nil {
		return "", nil, err
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	u.ID = hex.EncodeToString(b)
	u.Blocks = slices.Clone(u.Blocks)
	p := &pendingUpload{u, map[string]bool{}}
	for _, v := range s.meta.Versions(u.Ref) {
		for _, h := range v.Blocks {
			p.have[h] = true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[u.ID] = p // registered first, so housekeeping keeps these blocks
	seen := map[string]bool{}
	for _, h := range u.Blocks {
		if seen[h] {
			continue
		}
		seen[h] = true
		if (p.have[h] || u.User == u.Ref.Owner) && s.Blocks.Has(u.Ref.Owner, h) {
			p.have[h] = true
		} else {
			missing = append(missing, h)
		}
	}
	return u.ID, missing, nil
}

func (s *Sync) upload(id, user string) (*pendingUpload, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.pending[id]
	if !ok || u.User != user {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

// PutBlock accepts only blocks announced by the upload.
func (s *Sync) PutBlock(uploadID, user, hash string, frame []byte) error {
	u, err := s.upload(uploadID, user)
	if err != nil {
		return err
	}
	if !slices.Contains(u.Blocks, hash) {
		return domain.ErrForbidden
	}
	if err := s.Blocks.Put(u.Ref.Owner, hash, frame); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u.have[hash] = true
	return nil
}

// Commit is the moment the new version exists. It fails with ErrConflict if
// someone else committed first.
func (s *Sync) Commit(uploadID, user string) (domain.Version, error) {
	u, err := s.upload(uploadID, user)
	if err != nil {
		return domain.Version{}, err
	}
	s.mu.Lock()
	complete := true
	for _, h := range u.Blocks {
		complete = complete && u.have[h]
	}
	s.mu.Unlock()
	if !complete {
		return domain.Version{}, domain.ErrMissing
	}
	v, err := s.meta.Append(u.Ref, u.Base, domain.Version{Blocks: u.Blocks, Size: u.Size, Device: u.Device})
	if err != nil && !errors.Is(err, domain.ErrConflict) {
		return v, err
	}
	s.mu.Lock()
	delete(s.pending, uploadID)
	s.mu.Unlock()
	if err == nil {
		s.notify(u.Ref)
	}
	return v, err
}

func (s *Sync) notify(ref domain.Ref) {
	for _, user := range s.meta.Watchers(ref) {
		s.hub.Publish(user)
	}
}

// Delete is a new "tombstone" version, so it syncs like any other change.
func (s *Sync) Delete(user, device string, ref domain.Ref, base int) error {
	if err := s.canWrite(ref, user); err != nil {
		return err
	}
	_, err := s.meta.Append(ref, base, domain.Version{Deleted: true, Device: device})
	if err == nil {
		s.notify(ref)
	}
	return err
}

// Version returns revision n of a file; n == 0 means the latest.
func (s *Sync) Version(user string, ref domain.Ref, n int) (domain.Version, error) {
	vs, err := s.Revisions(user, ref)
	if err != nil {
		return domain.Version{}, err
	}
	for i := len(vs) - 1; i >= 0; i-- {
		if n == 0 || vs[i].Number == n {
			return vs[i], nil
		}
	}
	return domain.Version{}, domain.ErrNotFound
}

func (s *Sync) Revisions(user string, ref domain.Ref) ([]domain.Version, error) {
	if ok, _ := s.meta.Access(ref, user); !ok {
		return nil, domain.ErrForbidden
	}
	vs := s.meta.Versions(ref)
	if len(vs) == 0 {
		return nil, domain.ErrNotFound
	}
	return vs, nil
}

// Block returns a block only if it belongs to some version of a file the user
// may read. Knowing a hash is not enough.
func (s *Sync) Block(user string, ref domain.Ref, hash string) ([]byte, error) {
	vs, err := s.Revisions(user, ref)
	if err != nil {
		return nil, err
	}
	for _, v := range vs {
		if slices.Contains(v.Blocks, hash) {
			return s.Blocks.Get(ref.Owner, hash)
		}
	}
	return nil, domain.ErrForbidden
}

func (s *Sync) Share(owner, path, with string, write bool) error {
	ref := domain.Ref{Owner: owner, Path: path}
	if err := s.meta.Grant(ref, with, write); err != nil {
		return err
	}
	s.hub.Publish(with)
	return nil
}

// Changes returns journal entries after cursor without waiting.
func (s *Sync) Changes(user string, cursor int) ([]domain.Change, int) {
	return s.meta.ChangesSince(user, cursor)
}

// Poll is the long poll: return as soon as there is something after cursor, or
// empty-handed when ctx expires.
func (s *Sync) Poll(ctx context.Context, user string, cursor int) ([]domain.Change, int) {
	for {
		wake := s.hub.Subscribe(user) // subscribe first, then check
		if changes, next := s.meta.ChangesSince(user, cursor); len(changes) > 0 {
			return changes, next
		}
		select {
		case <-wake:
		case <-ctx.Done():
			return nil, cursor
		}
	}
}

// Housekeep applies the revision limit, deletes blocks nothing references and
// moves blocks only old revisions need to cold storage.
func (s *Sync) Housekeep(keepVersions int) (cooled, deleted int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock() // no new upload may start while we decide what is dead
	hot, referenced := map[string]bool{}, map[string]bool{}
	for _, ref := range s.meta.Refs() {
		s.meta.Prune(ref, keepVersions)
		vs := s.meta.Versions(ref)
		for i, v := range vs {
			for _, h := range v.Blocks {
				referenced[blockKey(ref.Owner, h)] = true
				if i == len(vs)-1 {
					hot[blockKey(ref.Owner, h)] = true
				}
			}
		}
	}
	for _, u := range s.pending {
		for _, h := range u.Blocks {
			referenced[blockKey(u.Ref.Owner, h)] = true
			hot[blockKey(u.Ref.Owner, h)] = true
		}
	}
	keys, err := s.Blocks.Repo.Keys()
	if err != nil {
		return 0, 0, err
	}
	for _, k := range keys {
		switch {
		case !referenced[k]:
			if err := s.Blocks.Repo.Delete(k); err != nil {
				return cooled, deleted, err
			}
			deleted++
		case !hot[k] && strings.Contains(k, "/"):
			if s.Blocks.Repo.Cool(k) == nil { // fails if it is cold already
				cooled++
			}
		}
	}
	return cooled, deleted, nil
}
