// Package demo is the narrated scenarios.
package demo

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"path/filepath"

	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/repository"
	"prototypes/24-object-storage/internal/service"
)

// Engine opens the storage engine of one data node.
type Engine func(dir string) (repository.BlobRepository, error)

// Builder wires a whole cluster that uses the given engine.
type Builder func(dir string, e Engine) (*service.Objects, *repository.ShardedObjects, error)

func Packed(segmentLimit int64) Engine {
	return func(dir string) (repository.BlobRepository, error) {
		return repository.NewSegmentStore(dir, segmentLimit)
	}
}

func OneFilePerBlob(dir string) (repository.BlobRepository, error) {
	return repository.NewFilePerBlob(dir)
}

func random(n int, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, 1))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

func section(title string) { fmt.Printf("\n=== %s ===\n", title) }

func Run(dir string, build Builder) error {
	s, table, err := build(filepath.Join(dir, "packed"), Packed(256<<10))
	if err != nil {
		return err
	}
	fmt.Println("Cluster: 6 racks x 3 data nodes = 18 nodes, 8 metadata shards")
	disk := func() int64 { b, _ := s.Data.Usage(); return b }
	video := random(400_000, 7)

	section("1. Buckets, objects, and two ways to survive disk loss")
	for _, b := range []domain.Bucket{{Name: "hot", Policy: domain.Replicated}, {Name: "archive", Policy: domain.Erasure}} {
		if err := s.CreateBucket(b); err != nil {
			return err
		}
		before := disk()
		if _, err := s.Put(b.Name, "video.bin", "application/octet-stream", video); err != nil {
			return err
		}
		used := disk() - before
		_, _, st, err := s.Get(b.Name, "video.bin", "")
		if err != nil {
			return err
		}
		fmt.Printf("%-8s %-15s 400000 B stored as %7d B on disk (%.2fx), read touches %d node(s)\n",
			b.Name, b.Policy.Name, used, float64(used)/400_000, st.NodesRead)
	}

	section("2. Small objects: one file each (naive) vs packed into segment files")
	naive, _, err := build(filepath.Join(dir, "naive"), OneFilePerBlob)
	if err != nil {
		return err
	}
	if err := naive.CreateBucket(domain.Bucket{Name: "hot", Policy: domain.Replicated}); err != nil {
		return err
	}
	_, packedBefore := s.Data.Usage()
	for i := 0; i < 300; i++ {
		for _, store := range []*service.Objects{s, naive} {
			if _, err := store.Put("hot", fmt.Sprintf("thumbs/%03d.jpg", i), "image/jpeg", random(700, uint64(i))); err != nil {
				return err
			}
		}
	}
	_, packed := s.Data.Usage()
	_, separate := naive.Data.Usage()
	fmt.Printf("300 objects x 3 replicas = 900 blobs\n  FilePerBlob:  %d files (%d KB of 4K blocks for %d KB of data)\n  SegmentStore: %d new files (%d in total)\n",
		separate, separate*4, 900*700/1000, packed-packedBefore, packed)

	section("3. Listing: listing table vs asking every shard")
	keys, next, err := s.List("hot", "thumbs/", "", 3)
	if err != nil {
		return err
	}
	fmt.Printf("page 1 (limit 3): %v, next marker %q\n", keys, next)
	keys, _, _ = s.List("hot", "thumbs/", next, 3)
	fmt.Printf("page 2:           %v\n", keys)
	for _, repo := range []struct {
		name string
		r    repository.ObjectRepository
	}{{"listing table", table}, {"scatter-gather", repository.ScatterGather{ShardedObjects: table}}} {
		got, _, examined := repo.r.List("hot", "thumbs/00", "", 100)
		fmt.Printf("%-15s prefix thumbs/00: examined %3d rows to return %d keys\n", repo.name, examined, len(got))
	}

	section("4. Node loss: reads keep working, then repair restores redundancy")
	v, err := s.Stat("archive", "video.bin", "")
	if err != nil {
		return err
	}
	info, _ := s.Data.Locate(v.BlobIDs[0])
	for _, c := range info.Chunks[:4] { // four DATA shards die
		n := s.Data.Node(c.Node)
		n.SetAlive(false)
		fmt.Printf("  killed %s (%s), shard %d\n", n.ID, n.Rack, c.Index)
	}
	got, _, st, err := s.Get("archive", "video.bin", "")
	if err != nil {
		return err
	}
	fmt.Printf("read with 4/12 shards gone: intact=%v reconstructed=%v\n", bytes.Equal(got, video), st.Reconstructed)
	fifth := s.Data.Node(info.Chunks[4].Node)
	fifth.SetAlive(false)
	_, _, _, err = s.Get("archive", "video.bin", "")
	fmt.Printf("a 5th node dies before repair: %v\n", err)
	fifth.SetAlive(true)

	rep := s.Repair()
	fmt.Printf("repair: %d chunks missing, %d rebuilt, %d KB read over the network\n", rep.Missing, rep.Rebuilt, rep.BytesRead/1000)
	if rep.Unavailable > 0 {
		fmt.Printf("%d blob(s) cannot be repaired right now: all 3 replicas sit on the 4 dead nodes\n", rep.Unavailable)
	}
	fmt.Println("lesson: 3x replication tolerates any 2 losses; 8+4 tolerates any 4, with less extra disk")
	_, _, st, err = s.Get("archive", "video.bin", "")
	fmt.Printf("after repair (dead nodes still dead): err=%v reconstructed=%v\n", err, st.Reconstructed)
	for _, n := range s.Data.Nodes {
		n.SetAlive(true)
	}

	section("5. Silent corruption is caught by checksums")
	info, _ = s.Data.Locate(v.BlobIDs[0])
	c := info.Chunks[2]
	node := s.Data.Node(c.Node)
	if err := node.Corrupt(c.ID); err != nil {
		return err
	}
	_, err = node.Get(c.ID)
	fmt.Printf("flipped a byte on %s: reading that shard says %q\n", node.ID, err)
	got, _, st, err = s.Get("archive", "video.bin", "")
	if err != nil {
		return err
	}
	fmt.Printf("client still gets correct bytes=%v (rebuilt from parity=%v); scrubber rebuilds %d chunk\n",
		bytes.Equal(got, video), st.Reconstructed, s.Repair().Rebuilt)

	section("6. Versioning and delete markers")
	if err := s.CreateBucket(domain.Bucket{Name: "docs", Versioning: true, Policy: domain.Replicated}); err != nil {
		return err
	}
	v1, err := s.Put("docs", "plan.txt", "text/plain", []byte("draft"))
	if err != nil {
		return err
	}
	if _, err := s.Put("docs", "plan.txt", "text/plain", []byte("final")); err != nil {
		return err
	}
	latest, _, _, _ := s.Get("docs", "plan.txt", "")
	old, _, _, _ := s.Get("docs", "plan.txt", v1.VersionID)
	fmt.Printf("latest=%q, version %s=%q\n", latest, v1.VersionID, old)
	if err := s.Delete("docs", "plan.txt", ""); err != nil {
		return err
	}
	_, _, _, err = s.Get("docs", "plan.txt", "")
	old, _, _, _ = s.Get("docs", "plan.txt", v1.VersionID)
	fmt.Printf("after DELETE: latest -> %v, but version %s still reads %q\n", err, v1.VersionID, old)

	section("7. Multipart upload")
	id, err := s.InitMultipart("archive", "backup.tar", "application/x-tar")
	if err != nil {
		return err
	}
	whole := random(300_000, 99)
	var etags []string
	for i := 0; i < 3; i++ {
		tag, err := s.UploadPart(id, i+1, whole[i*100_000:(i+1)*100_000])
		if err != nil {
			return err
		}
		etags = append(etags, tag)
	}
	_, err = s.CompleteMultipart(id, []string{etags[0], "wrong", etags[2]})
	fmt.Println("complete with a bad ETag:", err)
	mv, err := s.CompleteMultipart(id, etags)
	if err != nil {
		return err
	}
	got, _, _, err = s.Get("archive", "backup.tar", "")
	if err != nil {
		return err
	}
	fmt.Printf("complete ok: ETag %s, %d parts, intact=%v\n", mv.ETag, len(mv.BlobIDs), bytes.Equal(got, whole))

	section("8. Garbage collection and compaction")
	for i := 0; i < 250; i++ {
		if err := s.Delete("hot", fmt.Sprintf("thumbs/%03d.jpg", i), ""); err != nil {
			return err
		}
	}
	orphan, err := s.InitMultipart("hot", "abandoned.iso", "")
	if err != nil {
		return err
	}
	if _, err := s.UploadPart(orphan, 1, random(200_000, 5)); err != nil {
		return err
	}
	s.AbortMultipart(orphan)
	before := disk()
	fmt.Printf("deleted 250 objects + aborted an upload; disk use is still %d KB (deletes are lazy)\n", before/1000)
	swept, reclaimed, err := s.GC()
	if err != nil {
		return err
	}
	fmt.Printf("GC swept %d blobs, compaction reclaimed %d KB: %d KB -> %d KB\n", swept, reclaimed/1000, before/1000, disk()/1000)
	got, _, _, err = s.Get("hot", "thumbs/299.jpg", "")
	fmt.Printf("survivor thumbs/299.jpg still intact: %v\n", err == nil && bytes.Equal(got, random(700, 299)))

	section("9. Durability estimate (0.81% annual disk failure rate, independent failures)")
	for _, days := range []float64{365, 7} {
		fmt.Printf("repair within %3.0f days:  3 replicas %.1f nines (2.0x extra disk) | 8+4 erasure %.1f nines (0.5x extra disk)\n",
			days, service.YearlyNines(3, 2, 0.0081, days), service.YearlyNines(12, 4, 0.0081, days))
	}
	return nil
}
