// Package demo is the narrated scenarios.
package demo

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"time"

	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/client"
	"prototypes/15-file-sync/internal/compress"
	"prototypes/15-file-sync/internal/repository"
	"prototypes/15-file-sync/internal/service"
)

func section(t string) { fmt.Printf("\n=== %s ===\n", t) }

// report builds a realistic, partly repetitive text document.
func report(lines int) []byte {
	r := rand.New(rand.NewPCG(1, 2))
	regions := []string{"north", "south", "east", "west"}
	var b bytes.Buffer
	for i := 0; i < lines; i++ {
		fmt.Fprintf(&b, "order=%06d region=%s amount=%d.%02d status=shipped ref=%08x\n", i, regions[r.IntN(4)], r.IntN(5000), r.IntN(100), r.Uint32())
	}
	return b.Bytes()
}

// changed counts blocks of `after` that `before` does not contain.
func changed(sp chunker.Splitter, before, after []byte) (n, total, size int) {
	have := map[string]bool{}
	for _, b := range sp.Split(before) {
		have[service.HashBlock(b)] = true
	}
	for _, b := range sp.Split(after) {
		total++
		if !have[service.HashBlock(b)] {
			n++
			size += len(b)
		}
	}
	return n, total, size
}

func since(d *client.Device, before client.Traffic) client.Traffic {
	return client.Traffic{
		UpBlocks: d.Net.UpBlocks - before.UpBlocks, UpBytes: d.Net.UpBytes - before.UpBytes,
		DownBlocks: d.Net.DownBlocks - before.DownBlocks, DownBytes: d.Net.DownBytes - before.DownBytes,
	}
}

func Run(srv *service.Sync, sp chunker.Splitter, dir, walPath string) error {
	laptop := client.New("laptop", "asha", srv, sp)
	phone := client.New("phone", "asha", srv, sp)
	narrate := func(s string) { fmt.Println("  " + s) }
	laptop.Log, phone.Log = narrate, narrate
	doc := report(2000)
	ref := laptop.Own("sales.csv")

	section("1. First upload: split, hash, compress, encrypt")
	laptop.Write("sales.csv", doc)
	if err := laptop.Sync(); err != nil {
		return err
	}
	fmt.Printf("file %d bytes -> %d blocks, %d bytes on the wire after LZ compression (%.0f%%)\n",
		len(doc), laptop.Net.UpBlocks, laptop.Net.UpBytes, 100*float64(laptop.Net.UpBytes)/float64(len(doc)))
	if err := phone.Sync(); err != nil {
		return err
	}

	section("2. Long-poll notification + delta sync")
	woke := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	phoneBefore := phone.Net
	go func() { woke <- phone.Watch(ctx) }()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("phone has been holding a long poll open for 100 ms (no changes yet)")
	edited := slices.Concat(doc[:60_000], []byte("*** corrected ***\n"), doc[60_000:])
	before := laptop.Net
	start := time.Now()
	laptop.Write("sales.csv", edited)
	if err := laptop.Sync(); err != nil {
		return err
	}
	if err := <-woke; err != nil {
		return err
	}
	up, down := since(laptop, before), since(phone, phoneBefore)
	fmt.Printf("phone woken and updated %v after the edit; identical=%v\n", time.Since(start).Round(time.Millisecond), bytes.Equal(phone.Files[ref], edited))
	fmt.Printf("18-byte insert: uploaded %d block(s) / %d B, downloaded %d block(s) / %d B (file is %d B)\n",
		up.UpBlocks, up.UpBytes, down.DownBlocks, down.DownBytes, len(edited))

	section("3. Why block boundaries matter: insert one line at the START")
	shifted := append([]byte("# header added\n"), doc...)
	for _, c := range []struct {
		name string
		s    chunker.Splitter
	}{{"fixed 4 KB blocks", chunker.Fixed{Size: 4 << 10}}, {"content-defined", sp}} {
		n, total, size := changed(c.s, doc, shifted)
		fmt.Printf("%-18s %2d of %2d blocks changed -> %6d bytes to re-send\n", c.name, n, total, size)
	}

	section("4. Deduplication: a copy of the file costs no upload")
	before = laptop.Net
	laptop.Write("backup/sales-copy.csv", edited)
	if err := laptop.Sync(); err != nil {
		return err
	}
	fmt.Printf("copied %d bytes: uploaded %d blocks (only metadata was written)\n", len(edited), since(laptop, before).UpBlocks)

	section("5. Upload interrupted, then resumed")
	big := report(3000)[100_000:]
	laptop.Write("archive.log", bytes.ToUpper(big))
	laptop.FailAfter = 5
	before = laptop.Net
	fmt.Println("first attempt:", laptop.Sync())
	_, err := srv.Version("asha", laptop.Own("archive.log"), 0)
	fmt.Println("other devices see the pending file:", err)
	laptop.FailAfter = 0
	sent := since(laptop, before).UpBlocks
	before = laptop.Net
	if err := laptop.Sync(); err != nil {
		return err
	}
	fmt.Printf("retry sent %d blocks; the %d already stored were skipped\n", since(laptop, before).UpBlocks, sent)

	section("6. Conflict: both devices edit the same file")
	if err := phone.Sync(); err != nil {
		return err
	}
	laptop.Write("sales.csv", append(bytes.Clone(edited), "laptop: Q4 total added\n"...))
	phone.Write("sales.csv", append(bytes.Clone(edited), "phone: fixed a typo\n"...))
	if err := laptop.Sync(); err != nil { // arrives first and wins
		return err
	}
	if err := phone.Sync(); err != nil {
		return err
	}
	if err := laptop.Sync(); err != nil {
		return err
	}
	fmt.Printf("laptop's version won the path (first processed wins); both devices now have %d files, none lost\n", len(laptop.Files))

	section("7. Offline device catches up from its cursor")
	phone.Online = false
	for i := 1; i <= 3; i++ {
		laptop.Write("notes.txt", []byte(fmt.Sprintf("meeting notes, draft %d\n", i)))
		if err := laptop.Sync(); err != nil {
			return err
		}
	}
	delete(laptop.Files, laptop.Own("backup/sales-copy.csv"))
	if err := laptop.Sync(); err != nil {
		return err
	}
	fmt.Println("phone while offline:", phone.Sync())
	phone.Online = true
	before = phone.Net
	if err := phone.Sync(); err != nil {
		return err
	}
	_, stillThere := phone.Files[phone.Own("backup/sales-copy.csv")]
	fmt.Printf("back online: notes = %q, deletion applied=%v, downloaded %d block(s) for 3 missed edits\n",
		bytes.TrimSpace(phone.Files[phone.Own("notes.txt")]), !stillThere, since(phone, before).DownBlocks)

	section("8. Sharing and permissions")
	ravi := client.New("ravi-pc", "ravi", srv, sp)
	_, err = srv.Version("ravi", ref, 0)
	fmt.Println("ravi reads asha's file before sharing:", err)
	if err := srv.Share("asha", "sales.csv", "ravi", false); err != nil {
		return err
	}
	if err := ravi.Sync(); err != nil {
		return err
	}
	fmt.Printf("after sharing read-only, ravi's folder has %d file(s)\n", len(ravi.Files))
	ravi.Files[ref] = []byte("ravi overwrote this")
	fmt.Println("ravi tries to push an edit:", ravi.Sync())

	section("9. Revisions, cold storage and encryption at rest")
	revs, err := srv.Revisions("asha", ref)
	if err != nil {
		return err
	}
	fmt.Printf("sales.csv has %d revisions; restoring revision 1 (%d bytes)\n", len(revs), revs[0].Size)
	before = laptop.Net
	laptop.Write("sales.csv", doc) // restore = save the old content as a NEW version
	if err := laptop.Sync(); err != nil {
		return err
	}
	v, err := srv.Version("asha", ref, 0)
	if err != nil {
		return err
	}
	fmt.Printf("restored as version %d, uploading %d blocks (the old ones are still stored)\n", v.Number, since(laptop, before).UpBlocks)
	hn, hb, _, _ := srv.Blocks.Repo.Stats()
	cooled, deleted, err := srv.Housekeep(2)
	if err != nil {
		return err
	}
	hn2, hb2, cn, cb := srv.Blocks.Repo.Stats()
	fmt.Printf("keep 2 revisions: hot %d blocks/%d B -> %d/%d B, moved to cold %d (%d/%d B), deleted %d\n",
		hn, hb, hn2, hb2, cooled, cn, cb, deleted)
	leaked, cipherIn, cipherOut := false, 0, 0
	err = filepath.WalkDir(filepath.Join(dir, "blocks"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		leaked = leaked || bytes.Contains(b, []byte("region="))
		cipherIn += len(b)
		cipherOut += len(compress.Compress(b))
		return err
	})
	if err != nil {
		return err
	}
	fmt.Printf("searching every stored block for the text %q: found=%v (compressed, then AES-GCM)\n", "region=", leaked)
	sample := report(200)
	fmt.Printf("order matters: LZ shrinks the plain text to %d%%, but the stored ciphertext only to %d%%\n",
		100*len(compress.Compress(sample))/len(sample), 100*cipherOut/cipherIn)

	section("10. Metadata server restart")
	again, err := repository.OpenJournaled(walPath)
	if err != nil {
		return err
	}
	defer again.Close()
	vs := again.Versions(ref)
	fmt.Printf("replayed the write-ahead log: sales.csv is at version %d with %d revisions kept, %d files known\n",
		vs[len(vs)-1].Number, len(vs), len(again.Refs()))
	return nil
}
