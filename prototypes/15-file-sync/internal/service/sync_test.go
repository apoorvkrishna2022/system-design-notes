package service_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/client"
	"prototypes/15-file-sync/internal/compress"
	"prototypes/15-file-sync/internal/domain"
	"prototypes/15-file-sync/internal/notify"
	"prototypes/15-file-sync/internal/repository"
	"prototypes/15-file-sync/internal/service"
)

var split = chunker.ContentDefined{Min: 256, Max: 4096, Bits: 9}

func setup(t *testing.T) (*service.Sync, string) {
	dir := t.TempDir()
	meta, err := repository.OpenJournaled(filepath.Join(dir, "wal"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { meta.Close() })
	blocks := service.BlockServer{Repo: repository.Tiered{Dir: filepath.Join(dir, "blocks")}, Master: []byte("test key")}
	return service.New(meta, blocks, notify.NewHub()), dir
}

func content(seed, lines int) []byte {
	var b bytes.Buffer
	for i := 0; i < lines; i++ {
		fmt.Fprintf(&b, "%d:%d:%d\n", seed, i, i*i*7919+seed)
	}
	return b.Bytes()
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestConflictKeepsBothVersions(t *testing.T) {
	s, _ := setup(t)
	a, b := client.New("a", "u", s, split), client.New("b", "u", s, split)
	ref := a.Own("f.txt")
	a.Write("f.txt", []byte("base"))
	must(t, a.Sync())
	must(t, b.Sync())
	a.Write("f.txt", []byte("from a"))
	b.Write("f.txt", []byte("from b"))
	must(t, a.Sync())
	must(t, b.Sync())
	must(t, a.Sync())
	copyRef := a.Own("f (b conflicted copy).txt")
	for _, d := range []*client.Device{a, b} {
		if string(d.Files[ref]) != "from a" || string(d.Files[copyRef]) != "from b" {
			t.Fatalf("%s: %q %q", d.Name, d.Files[ref], d.Files[copyRef])
		}
	}
}

func TestDeltaDedupResumeAndOffline(t *testing.T) {
	s, _ := setup(t)
	a, b := client.New("a", "u", s, split), client.New("b", "u", s, split)
	data := content(1, 3000)
	a.Write("big", data)
	a.FailAfter = 3
	if a.Sync() == nil {
		t.Fatal("expected a dropped connection")
	}
	if _, err := s.Version("u", a.Own("big"), 0); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("pending upload is visible:", err)
	}
	a.FailAfter = 0
	must(t, a.Sync())
	total := len(split.Split(data))
	if a.Net.UpBlocks != total {
		t.Fatalf("resume re-sent blocks: %d of %d", a.Net.UpBlocks, total)
	}
	must(t, b.Sync())

	b.Online = false
	edited := append([]byte("new first line\n"), data...)
	a.Write("big", edited)
	a.Write("copy", data)
	before := a.Net.UpBlocks
	must(t, a.Sync())
	if n := a.Net.UpBlocks - before; n > 2 {
		t.Fatalf("delta sync/dedup uploaded %d blocks", n)
	}
	if !errors.Is(b.Sync(), domain.ErrOffline) {
		t.Fatal("offline device synced")
	}
	b.Online = true
	before = b.Net.DownBlocks
	must(t, b.Sync())
	if !bytes.Equal(b.Files[b.Own("big")], edited) || !bytes.Equal(b.Files[b.Own("copy")], data) {
		t.Fatal("offline catch-up wrong")
	}
	if n := b.Net.DownBlocks - before; n > 2 {
		t.Fatalf("downloaded %d blocks", n)
	}
	delete(a.Files, a.Own("copy"))
	must(t, a.Sync())
	must(t, b.Sync())
	if _, ok := b.Files[b.Own("copy")]; ok {
		t.Fatal("delete not propagated")
	}
}

func TestLongPoll(t *testing.T) {
	s, _ := setup(t)
	a, b := client.New("a", "u", s, split), client.New("b", "u", s, split)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error)
	go func() { done <- b.Watch(ctx) }()
	a.Write("f", []byte("hello"))
	must(t, a.Sync())
	must(t, <-done)
	if string(b.Files[b.Own("f")]) != "hello" {
		t.Fatal("not delivered")
	}
	short, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if err := b.Watch(short); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("expected a timeout:", err)
	}
}

func TestOnlyOneConcurrentCommitWins(t *testing.T) {
	s, _ := setup(t)
	var wg sync.WaitGroup
	wins := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, _, err := s.Begin(domain.Upload{User: "u", Ref: domain.Ref{Owner: "u", Path: "f"}})
			if err != nil {
				t.Error(err)
				return
			}
			_, err = s.Commit(id, "u")
			wins <- err == nil
		}()
	}
	wg.Wait()
	close(wins)
	n := 0
	for w := range wins {
		if w {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d commits from the same base succeeded", n)
	}
}

func TestSharingCannotStealBlocksByHash(t *testing.T) {
	s, _ := setup(t)
	owner := client.New("o", "owner", s, split)
	owner.Write("secret", []byte("top secret contents"))
	owner.Write("shared", []byte("hello"))
	must(t, owner.Sync())
	must(t, s.Share("owner", "shared", "eve", true))
	secretHash := service.HashBlock([]byte("top secret contents"))
	ref := domain.Ref{Owner: "owner", Path: "shared"}
	id, missing, err := s.Begin(domain.Upload{User: "eve", Ref: ref, Base: 1, Blocks: []string{secretHash}})
	must(t, err)
	if len(missing) != 1 {
		t.Fatal("eve must be asked to prove she has the block")
	}
	if _, err := s.Commit(id, "eve"); !errors.Is(err, domain.ErrMissing) {
		t.Fatal("committed a block she never had:", err)
	}
	if _, err := s.Block("eve", ref, secretHash); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("leaked:", err)
	}
	if err := s.PutBlock(id, "eve", secretHash, compress.Compress([]byte("a guess"))); !errors.Is(err, domain.ErrCorrupt) {
		t.Fatal("wrong content accepted:", err)
	}
}

func TestEncryptedAtRestAndTamperDetected(t *testing.T) {
	s, dir := setup(t)
	a := client.New("a", "u", s, split)
	plain := []byte("findme findme findme")
	a.Write("f", plain)
	must(t, a.Sync())
	p := filepath.Join(dir, "blocks", "hot", "u", service.HashBlock(plain))
	raw, err := os.ReadFile(p)
	must(t, err)
	if bytes.Contains(raw, []byte("findme")) {
		t.Fatal("plaintext on disk")
	}
	raw[len(raw)-1] ^= 1
	must(t, os.WriteFile(p, raw, 0o600))
	if _, err := s.Blocks.Get("u", service.HashBlock(plain)); !errors.Is(err, domain.ErrCorrupt) {
		t.Fatal("tampering not detected:", err)
	}
}

func TestHousekeepingAndReplay(t *testing.T) {
	s, dir := setup(t)
	a := client.New("a", "u", s, split)
	for i := 1; i <= 4; i++ {
		a.Write("f", content(i, 200))
		must(t, a.Sync())
	}
	cooled, deleted, err := s.Housekeep(2)
	must(t, err)
	if cooled == 0 || deleted == 0 {
		t.Fatal(cooled, deleted)
	}
	old, err := s.Version("u", a.Own("f"), 3)
	must(t, err)
	for _, h := range old.Blocks { // cold blocks are still readable
		if _, err := s.Blocks.Get("u", h); err != nil {
			t.Fatal(err)
		}
	}
	// A torn final record (crash mid-write) is ignored on replay.
	wal := filepath.Join(dir, "wal")
	f, err := os.OpenFile(wal, os.O_APPEND|os.O_WRONLY, 0o600)
	must(t, err)
	f.WriteString(`{"Op":"app`)
	f.Close()
	again, err := repository.OpenJournaled(wal)
	must(t, err)
	defer again.Close()
	vs := again.Versions(a.Own("f"))
	if len(vs) != 2 || vs[1].Number != 4 {
		t.Fatal(vs)
	}
}
