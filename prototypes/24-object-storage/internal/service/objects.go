package service

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sync"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/repository"
)

// Objects is the stateless API layer: it orchestrates metadata and data.
// (An IAM check would sit in front of every method.)
type Objects struct {
	buckets repository.BucketRepository
	objects repository.ObjectRepository
	uploads repository.UploadRepository
	Data    *DataStore

	// gc stops the collector from sweeping a blob that has been written but
	// whose metadata is not committed yet, or that a reader has just looked
	// up. Readers and writers share it; GC and repair take it alone.
	gc sync.RWMutex
}

func NewObjects(b repository.BucketRepository, o repository.ObjectRepository, u repository.UploadRepository, d *DataStore) *Objects {
	return &Objects{buckets: b, objects: o, uploads: u, Data: d}
}

// etag is the MD5 of the content, as S3-style APIs use for simple uploads.
func etag(data []byte) string { s := md5.Sum(data); return hex.EncodeToString(s[:]) }

func (s *Objects) CreateBucket(b domain.Bucket) error { return s.buckets.Create(b) }

// commit appends a new version. Objects are immutable: an "overwrite" is a new
// blob plus a new metadata row. Without versioning the old row is replaced and
// its blob becomes garbage for the collector.
func (s *Objects) commit(b domain.Bucket, key string, v domain.Version) domain.Version {
	v.VersionID = newID()[:12]
	if b.Versioning {
		s.objects.Append(b.Name, key, v)
	} else {
		s.objects.Replace(b.Name, key, v)
	}
	return v
}

// Put writes data first and metadata second. A crash in between leaves an
// orphan blob (harmless, collected later), never a name pointing nowhere.
func (s *Objects) Put(bucket, key, contentType string, data []byte) (domain.Version, error) {
	s.gc.RLock()
	defer s.gc.RUnlock()
	b, err := s.buckets.Get(bucket)
	if err != nil {
		return domain.Version{}, err
	}
	id, err := s.Data.Put(data, b.Policy)
	if err != nil {
		return domain.Version{}, err
	}
	return s.commit(b, key, domain.Version{BlobIDs: []string{id}, Size: len(data), ETag: etag(data), ContentType: contentType}), nil
}

// Stat returns the latest version, or a specific one if versionID != "".
func (s *Objects) Stat(bucket, key, versionID string) (domain.Version, error) {
	if _, err := s.buckets.Get(bucket); err != nil {
		return domain.Version{}, err
	}
	vs := s.objects.Versions(bucket, key)
	for i := len(vs) - 1; i >= 0; i-- {
		if versionID == "" || vs[i].VersionID == versionID {
			if vs[i].DeleteMarker {
				break
			}
			return vs[i], nil
		}
	}
	return domain.Version{}, domain.ErrNoKey
}

func (s *Objects) Get(bucket, key, versionID string) ([]byte, domain.Version, domain.ReadStats, error) {
	var total domain.ReadStats
	s.gc.RLock()
	defer s.gc.RUnlock()
	v, err := s.Stat(bucket, key, versionID)
	if err != nil {
		return nil, v, total, err
	}
	var out []byte
	for _, id := range v.BlobIDs {
		data, st, err := s.Data.Get(id)
		if err != nil {
			return nil, v, total, err
		}
		out = append(out, data...)
		total.NodesRead += st.NodesRead
		total.Reconstructed = total.Reconstructed || st.Reconstructed
	}
	return out, v, total, nil
}

// Delete on a versioned bucket only adds a delete marker (undoable). Passing a
// versionID, or deleting from an unversioned bucket, removes the row for real.
func (s *Objects) Delete(bucket, key, versionID string) error {
	b, err := s.buckets.Get(bucket)
	if err != nil {
		return err
	}
	if b.Versioning && versionID == "" {
		s.commit(b, key, domain.Version{DeleteMarker: true})
		return nil
	}
	s.objects.Remove(bucket, key, versionID)
	return nil
}

func (s *Objects) List(bucket, prefix, after string, limit int) ([]string, string, error) {
	if _, err := s.buckets.Get(bucket); err != nil {
		return nil, "", err
	}
	keys, next, _ := s.objects.List(bucket, prefix, after, limit)
	return keys, next, nil
}

func (s *Objects) InitMultipart(bucket, key, contentType string) (string, error) {
	if _, err := s.buckets.Get(bucket); err != nil {
		return "", err
	}
	id := newID()[:12]
	s.uploads.Create(domain.Upload{ID: id, Bucket: bucket, Key: key, ContentType: contentType})
	return id, nil
}

// UploadPart may be called in parallel and repeated: re-sending a part number
// simply replaces it, which makes retries safe.
func (s *Objects) UploadPart(uploadID string, num int, data []byte) (string, error) {
	s.gc.RLock()
	defer s.gc.RUnlock()
	u, ok := s.uploads.Get(uploadID)
	if !ok {
		return "", domain.ErrNoUpload
	}
	b, err := s.buckets.Get(u.Bucket)
	if err != nil {
		return "", err
	}
	id, err := s.Data.Put(data, b.Policy)
	if err != nil {
		return "", err
	}
	tag := etag(data)
	return tag, s.uploads.SetPart(uploadID, num, domain.Part{BlobID: id, Size: len(data), ETag: tag})
}

// CompleteMultipart checks the client's list of ETags, then commits one object
// whose metadata points at the parts in order. No bytes are copied. The final
// ETag is MD5(concatenated part digests)-N, so it is NOT the MD5 of the file.
func (s *Objects) CompleteMultipart(uploadID string, etags []string) (domain.Version, error) {
	s.gc.RLock()
	defer s.gc.RUnlock()
	u, ok := s.uploads.Get(uploadID)
	if !ok {
		return domain.Version{}, domain.ErrNoUpload
	}
	b, err := s.buckets.Get(u.Bucket)
	if err != nil {
		return domain.Version{}, err
	}
	v := domain.Version{ContentType: u.ContentType}
	var digests []byte
	for i, want := range etags {
		p, ok := u.Parts[i+1]
		if !ok || p.ETag != want {
			return domain.Version{}, fmt.Errorf("%w: part %d is missing or has a different ETag", domain.ErrInvalidPart, i+1)
		}
		v.BlobIDs = append(v.BlobIDs, p.BlobID)
		v.Size += p.Size
		d, _ := hex.DecodeString(p.ETag)
		digests = append(digests, d...)
	}
	v.ETag = fmt.Sprintf("%s-%d", etag(digests), len(etags))
	v = s.commit(b, u.Key, v)
	s.uploads.Delete(uploadID)
	return v, nil
}

// AbortMultipart drops the upload; its parts become garbage.
func (s *Objects) AbortMultipart(uploadID string) { s.uploads.Delete(uploadID) }

// Repair rebuilds lost or corrupt chunks.
func (s *Objects) Repair() domain.RepairReport {
	s.gc.Lock()
	defer s.gc.Unlock()
	return s.Data.repair()
}

// GC marks everything reachable from metadata or an open upload, sweeps the
// rest, then compacts segment files that are mostly dead.
func (s *Objects) GC() (swept int, reclaimed int64, err error) {
	s.gc.Lock()
	defer s.gc.Unlock()
	live := s.objects.LiveBlobs()
	for _, id := range s.uploads.Blobs() {
		live[id] = true
	}
	swept = s.Data.sweep(live)
	for _, n := range s.Data.Nodes {
		r, err := n.Compact(0.7)
		reclaimed += r
		if err != nil {
			return swept, reclaimed, err
		}
	}
	return swept, reclaimed, nil
}
