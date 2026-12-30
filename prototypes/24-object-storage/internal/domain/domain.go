// Package domain holds the entities and errors shared by every layer. It
// imports no other layer.
package domain

import "errors"

// Policy says how a blob is protected.
type Policy struct {
	Name     string
	Replicas int // replication: number of full copies
	K, M     int // erasure coding: k data + m parity (K > 0 selects EC)
}

var (
	Replicated = Policy{Name: "3x-replication", Replicas: 3}
	Erasure    = Policy{Name: "8+4-erasure", K: 8, M: 4}
)

type Bucket struct {
	Name       string
	Versioning bool
	Policy     Policy
}

// Version is one immutable version of an object's metadata.
type Version struct {
	VersionID    string
	BlobIDs      []string // one, or one per part for multipart objects
	Size         int
	ETag         string
	ContentType  string
	DeleteMarker bool
}

// Part is one piece of an in-progress multipart upload.
type Part struct {
	BlobID string
	Size   int
	ETag   string
}

type Upload struct {
	ID, Bucket, Key, ContentType string
	Parts                        map[int]Part
}

// ReadStats shows what a read cost: the latency trade-off between policies.
type ReadStats struct {
	NodesRead     int
	Reconstructed bool
}

// RepairReport counts what a repair pass did.
type RepairReport struct {
	Missing, Rebuilt, Unavailable int
	BytesRead                     int64 // network traffic needed to rebuild
}

var (
	ErrNoBucket    = errors.New("NoSuchBucket")
	ErrNoKey       = errors.New("NoSuchKey")
	ErrExists      = errors.New("BucketAlreadyExists")
	ErrNoUpload    = errors.New("NoSuchUpload")
	ErrInvalidPart = errors.New("InvalidPart")
	ErrNodeDown    = errors.New("data node unreachable")
	ErrNoBlob      = errors.New("blob not on this node")
	ErrCorrupt     = errors.New("checksum mismatch (corrupted data)")
)
