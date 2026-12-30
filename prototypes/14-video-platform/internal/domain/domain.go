// Package domain holds entities and errors. It imports no other layer.
package domain

import "errors"

// Status of a video: uploading -> processing -> ready | failed.
type Status string

const (
	Uploading  Status = "uploading"
	Processing Status = "processing"
	Ready      Status = "ready"
	Failed     Status = "failed"
)

type Video struct {
	ID, Title string
	Size      int
	Status    Status
	Error     string
}

// UploadSession remembers which chunks of a resumable upload have arrived.
type UploadSession struct {
	ID        string
	Size      int
	ChunkSize int
	Have      []bool
}

func (s UploadSession) Missing() []int {
	m := []int{}
	for i, ok := range s.Have {
		if !ok {
			m = append(m, i)
		}
	}
	return m
}

var (
	ErrNoVideo   = errors.New("no such video")
	ErrNoSession = errors.New("no such upload")
	ErrChunk     = errors.New("bad chunk")
	ErrState     = errors.New("video is not waiting for processing")
	ErrMalformed = errors.New("malformed video")
)
