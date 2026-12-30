// Package domain holds entities and errors. It imports no other layer.
package domain

import "errors"

// Ref identifies a file: a user's namespace plus a path inside it.
type Ref struct{ Owner, Path string }

// Version is one revision. A file's content is nothing but an ordered list of
// block hashes.
type Version struct {
	Number  int
	Blocks  []string
	Size    int
	Device  string
	Deleted bool
}

// Change is one row of the append-only change journal. Seq is the sync cursor.
type Change struct {
	Seq     int
	Ref     Ref
	Version int
	Device  string
}

// Upload is a "pending" file version: metadata announced, blocks still coming.
type Upload struct {
	ID, User, Device string
	Ref              Ref
	Base             int // version the client's edit started from
	Blocks           []string
	Size             int
}

var (
	ErrConflict  = errors.New("conflict: file changed since your base version")
	ErrForbidden = errors.New("permission denied")
	ErrNotFound  = errors.New("not found")
	ErrMissing   = errors.New("blocks missing")
	ErrCorrupt   = errors.New("block does not match its hash")
	ErrOffline   = errors.New("device is offline")
)
