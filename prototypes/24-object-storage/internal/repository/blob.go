// Package repository holds one interface per aggregate and its implementations.
package repository

// BlobRepository is the storage engine inside ONE data node. Two
// implementations exist so the chapter's comparison is a one-line swap:
// FilePerBlob (naive) and SegmentStore (small objects packed into big files).
type BlobRepository interface {
	Put(id string, data []byte) error
	Get(id string) ([]byte, error) // verifies the checksum
	Delete(id string)
	Retain(keep map[string]bool) // forget everything not in keep
	// Compact reclaims dead space in files that are less than minLive live.
	Compact(minLive float64) (reclaimed int64, err error)
	Corrupt(id string) error // fault injection: flip one byte on disk
	Usage() (bytes int64, files int)
}
