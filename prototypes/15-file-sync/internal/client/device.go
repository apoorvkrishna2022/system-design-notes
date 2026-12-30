// Package client is the sync agent that runs on a laptop or phone: a local
// folder, a memory of what was last synced, and the push/pull logic.
package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/compress"
	"prototypes/15-file-sync/internal/domain"
	"prototypes/15-file-sync/internal/service"
)

type synced struct {
	version int
	data    []byte // content at that version, to detect local edits
}

// Traffic counts what actually crossed the network.
type Traffic struct{ UpBlocks, UpBytes, DownBlocks, DownBytes int }

type Device struct {
	Name, User string
	Online     bool
	Files      map[domain.Ref][]byte // the local folder
	Net        Traffic
	// FailAfter simulates a dropped connection after that many block uploads
	// (0 = never).
	FailAfter int
	Log       func(string)

	srv      *service.Sync
	splitter chunker.Splitter
	index    map[domain.Ref]synced
	cache    map[string][]byte // blocks already held, never downloaded twice
	cursor   int
}

func New(name, user string, srv *service.Sync, sp chunker.Splitter) *Device {
	return &Device{Name: name, User: user, Online: true, Files: map[domain.Ref][]byte{}, Log: func(string) {},
		srv: srv, splitter: sp, index: map[domain.Ref]synced{}, cache: map[string][]byte{}}
}

// Own is a path in this user's namespace.
func (d *Device) Own(p string) domain.Ref { return domain.Ref{Owner: d.User, Path: p} }

func (d *Device) Write(p string, data []byte) { d.Files[d.Own(p)] = bytes.Clone(data) }

func (d *Device) dirty(ref domain.Ref) bool {
	data, ok := d.Files[ref]
	s, was := d.index[ref]
	if !ok {
		return was && s.data != nil // deleted locally
	}
	return !was || s.data == nil || !bytes.Equal(data, s.data)
}

// Sync pushes local edits, then pulls remote changes. Pushing first means a
// clash is detected by the server's version check and never silently
// overwrites local work.
func (d *Device) Sync() error {
	if !d.Online {
		return domain.ErrOffline
	}
	refs := map[domain.Ref]bool{}
	for r := range d.Files {
		refs[r] = true
	}
	for r := range d.index {
		refs[r] = true
	}
	ordered := slices.SortedFunc(maps.Keys(refs), func(a, b domain.Ref) int { return strings.Compare(a.Owner+a.Path, b.Owner+b.Path) })
	for _, ref := range ordered {
		if !d.dirty(ref) {
			continue
		}
		err := d.push(ref)
		if errors.Is(err, domain.ErrConflict) {
			err = d.resolve(ref)
		}
		if err != nil {
			return err
		}
	}
	return d.Pull()
}

func (d *Device) push(ref domain.Ref) error {
	base := d.index[ref].version
	data, exists := d.Files[ref]
	if !exists {
		if err := d.srv.Delete(d.User, d.Name, ref, base); err != nil {
			return err
		}
		d.index[ref] = synced{version: base + 1}
		return nil
	}
	blocks := d.splitter.Split(data)
	u := domain.Upload{User: d.User, Device: d.Name, Ref: ref, Base: base, Size: len(data)}
	byHash := map[string][]byte{}
	for _, b := range blocks {
		h := service.HashBlock(b)
		u.Blocks = append(u.Blocks, h)
		byHash[h] = bytes.Clone(b)
	}
	id, missing, err := d.srv.Begin(u)
	if err != nil {
		return err
	}
	for i, h := range missing {
		if d.FailAfter > 0 && i == d.FailAfter {
			return fmt.Errorf("connection lost after %d of %d blocks", i, len(missing))
		}
		frame := compress.Compress(byHash[h])
		if err := d.srv.PutBlock(id, d.User, h, frame); err != nil {
			return err
		}
		d.Net.UpBlocks++
		d.Net.UpBytes += len(frame)
	}
	v, err := d.srv.Commit(id, d.User)
	if err != nil {
		return err
	}
	maps.Copy(d.cache, byHash)
	d.index[ref] = synced{v.Number, append([]byte{}, data...)}
	return nil
}

// resolve keeps both versions: ours is renamed to a "conflicted copy" and
// uploaded as a new file; the path gets the server's version, which arrived
// first. A human decides how to merge.
func (d *Device) resolve(ref domain.Ref) error {
	mine, had := d.Files[ref]
	if had {
		ext := path.Ext(ref.Path)
		copyRef := d.Own(fmt.Sprintf("%s (%s conflicted copy)%s", strings.TrimSuffix(ref.Path, ext), d.Name, ext))
		d.Log(fmt.Sprintf("%s: conflict on %s; my edit kept as %q", d.Name, ref.Path, copyRef.Path))
		d.Files[copyRef] = mine
		if err := d.push(copyRef); err != nil {
			return err
		}
	}
	return d.fetch(ref)
}

// Pull applies every change after this device's cursor.
func (d *Device) Pull() error {
	if !d.Online {
		return domain.ErrOffline
	}
	changes, next := d.srv.Changes(d.User, d.cursor)
	want := map[domain.Ref]int{} // only the newest version of each file matters
	for _, c := range changes {
		want[c.Ref] = c.Version
	}
	for ref, v := range want {
		if v > d.index[ref].version && !d.dirty(ref) {
			if err := d.fetch(ref); err != nil {
				return err
			}
		}
	}
	d.cursor = next
	return nil
}

// fetch replaces the local file with the server's latest, downloading only the
// blocks this device does not already hold.
func (d *Device) fetch(ref domain.Ref) error {
	v, err := d.srv.Version(d.User, ref, 0)
	if err != nil {
		return err
	}
	if v.Deleted {
		delete(d.Files, ref)
		d.index[ref] = synced{version: v.Number}
		return nil
	}
	data := make([]byte, 0, v.Size)
	for _, h := range v.Blocks {
		b, ok := d.cache[h]
		if !ok {
			frame, err := d.srv.Block(d.User, ref, h)
			if err != nil {
				return err
			}
			if b, err = compress.Decompress(frame, service.MaxBlock); err != nil {
				return err
			}
			if service.HashBlock(b) != h {
				return domain.ErrCorrupt
			}
			d.cache[h] = b
			d.Net.DownBlocks++
			d.Net.DownBytes += len(frame)
		}
		data = append(data, b...)
	}
	d.Files[ref] = data
	d.index[ref] = synced{v.Number, bytes.Clone(data)}
	return nil
}

// Watch long-polls until something changes, then pulls it.
func (d *Device) Watch(ctx context.Context) error {
	if !d.Online {
		return domain.ErrOffline
	}
	if changes, _ := d.srv.Poll(ctx, d.User, d.cursor); len(changes) == 0 {
		return ctx.Err()
	}
	return d.Pull()
}
