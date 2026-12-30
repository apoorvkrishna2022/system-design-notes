package repository

import (
	"maps"
	"slices"
	"sync"

	"prototypes/24-object-storage/internal/domain"
)

// Chunk is one stored piece of a blob: a replica or an erasure shard.
type Chunk struct {
	ID    string // key on the data node
	Index int    // shard number (EC) or replica number
	Node  string
}

type BlobInfo struct {
	Policy domain.Policy
	Size   int
	Chunks []Chunk
}

// PlacementRepository is the cluster map: where each blob's chunks live. In
// production it is replicated with Raft/Paxos; losing it loses the data.
type PlacementRepository interface {
	Save(blobID string, info BlobInfo)
	Get(blobID string) (BlobInfo, bool)
	Delete(blobID string)
	IDs() []string
}

// UploadRepository tracks in-progress multipart uploads.
type UploadRepository interface {
	Create(u domain.Upload)
	Get(id string) (domain.Upload, bool)
	SetPart(id string, num int, p domain.Part) error
	Delete(id string)
	Blobs() []string // parts are live data even before completion
}

type Placements struct {
	mu sync.RWMutex
	m  map[string]BlobInfo
}

func NewPlacements() *Placements { return &Placements{m: map[string]BlobInfo{}} }

func (p *Placements) Save(id string, info BlobInfo) {
	p.mu.Lock()
	defer p.mu.Unlock()
	info.Chunks = slices.Clone(info.Chunks)
	p.m[id] = info
}

func (p *Placements) Get(id string) (BlobInfo, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	info, ok := p.m[id]
	info.Chunks = slices.Clone(info.Chunks)
	return info, ok
}

func (p *Placements) Delete(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.m, id)
}

func (p *Placements) IDs() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Sorted(maps.Keys(p.m))
}

type Uploads struct {
	mu sync.Mutex
	m  map[string]domain.Upload
}

func NewUploads() *Uploads { return &Uploads{m: map[string]domain.Upload{}} }

func (r *Uploads) Create(u domain.Upload) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u.Parts = map[int]domain.Part{}
	r.m[u.ID] = u
}

func (r *Uploads) Get(id string) (domain.Upload, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.m[id]
	u.Parts = maps.Clone(u.Parts)
	return u, ok
}

func (r *Uploads) SetPart(id string, num int, p domain.Part) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.m[id]
	if !ok {
		return domain.ErrNoUpload
	}
	u.Parts[num] = p
	return nil
}

func (r *Uploads) Delete(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.m, id)
}

func (r *Uploads) Blobs() (ids []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.m {
		for _, p := range u.Parts {
			ids = append(ids, p.BlobID)
		}
	}
	return ids
}
