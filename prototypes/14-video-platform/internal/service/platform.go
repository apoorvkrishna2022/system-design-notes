package service

import (
	"errors"
	"path"
	"strconv"
	"strings"
	"time"

	"prototypes/14-video-platform/internal/dag"
	"prototypes/14-video-platform/internal/domain"
	"prototypes/14-video-platform/internal/presign"
	"prototypes/14-video-platform/internal/repository"
)

// Platform ties upload, transcoding and metadata together.
type Platform struct {
	videos    repository.VideoRepository
	Blobs     repository.BlobRepository
	Uploads   Uploads
	Signer    presign.Signer
	Pipeline  Pipeline
	ChunkSize int

	completions chan completion // the completion queue (Kafka, SQS)
}

type completion struct {
	id   string
	err  error
	done chan struct{}
}

func NewPlatform(v repository.VideoRepository, b repository.BlobRepository, s repository.SessionRepository,
	signer presign.Signer, p Pipeline, chunkSize int) *Platform {
	pl := &Platform{videos: v, Blobs: b, Uploads: Uploads{s, b}, Signer: signer, Pipeline: p,
		ChunkSize: chunkSize, completions: make(chan completion)}
	go pl.completionHandler()
	return pl
}

// completionHandler consumes events and updates metadata. Workers only publish
// an event, so they never need to know about the database.
func (p *Platform) completionHandler() {
	for c := range p.completions {
		if c.err != nil {
			p.videos.Transition(c.id, domain.Processing, domain.Failed, c.err.Error())
		} else {
			p.videos.Transition(c.id, domain.Processing, domain.Ready, "")
		}
		close(c.done)
	}
}

// Ticket is what the client gets back before it sends any video bytes.
type Ticket struct {
	ID        string `json:"id"`
	UploadURL string `json:"uploadUrl"`
	ChunkSize int    `json:"chunkSize"`
	Chunks    int    `json:"chunks"`
}

// Create records metadata and issues the pre-signed URL. Video bytes never
// pass through the API server.
func (p *Platform) Create(title string, size int) (Ticket, error) {
	v := p.videos.Create(title, size)
	s, err := p.Uploads.Start(v.ID, size, p.ChunkSize)
	if err != nil {
		p.videos.Transition(v.ID, domain.Uploading, domain.Failed, err.Error())
		return Ticket{}, err
	}
	url := p.Signer.Sign("PUT", "/upload/"+v.ID, int64(size), 15*time.Minute)
	return Ticket{v.ID, url, p.ChunkSize, len(s.Have)}, nil
}

func (p *Platform) Video(id string) (domain.Video, error) {
	v, ok := p.videos.Get(id)
	if !ok {
		return v, domain.ErrNoVideo
	}
	return v, nil
}

// Process transcodes an uploaded video. A second call for the same video is
// rejected, so a duplicated "upload complete" event does no harm.
func (p *Platform) Process(id string) (dag.Report, error) {
	var rep dag.Report
	if v, ok := p.videos.Get(id); !ok || v.Status != domain.Uploading {
		return rep, domain.ErrState
	}
	original, err := p.Uploads.Assemble(id)
	if err != nil {
		return rep, err // incomplete upload: status stays "uploading"
	}
	if !p.videos.Transition(id, domain.Uploading, domain.Processing, "") {
		return rep, domain.ErrState // lost the race to another caller
	}
	if err = p.Blobs.Put("original/"+id, original); err == nil {
		var tasks []dag.Task
		if tasks, err = p.Pipeline.Build(id, original); err == nil {
			rep, err = p.Pipeline.Scheduler.Run(tasks)
		}
	}
	done := make(chan struct{})
	p.completions <- completion{id, err, done}
	<-done
	return rep, err
}

var errNotPlayable = errors.New("not found")

// Playback serves a file of a finished video only.
func (p *Platform) Playback(key string) ([]byte, error) {
	id, _, _ := strings.Cut(key, "/")
	// The id that is checked must be the folder that is read: no "..".
	if key != path.Clean(key) {
		return nil, errNotPlayable
	}
	if v, ok := p.videos.Get(id); !ok || v.Status != domain.Ready {
		return nil, errNotPlayable
	}
	return p.Blobs.Get("video/" + key)
}

// SegmentName is the key of a segment, used by clients and tests.
func SegmentName(id, rendition string, n int) string {
	return id + "/" + rendition + "/seg" + strconv.Itoa(n) + ".ts"
}
