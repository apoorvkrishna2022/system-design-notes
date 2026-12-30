package service_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"prototypes/08-url-shortener/internal/bloom"
	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/lru"
	"prototypes/08-url-shortener/internal/repository"
	"prototypes/08-url-shortener/internal/service"
)

func build(t *testing.T, dir string, now func() time.Time) (*service.Service, *repository.ShardedStore) {
	t.Helper()
	store, err := repository.OpenShardedStore(dir, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	counter, err := repository.OpenFileCounter(dir+"/counter", 100000)
	if err != nil {
		t.Fatal(err)
	}
	return service.New(store, store, lru.New(100, now), service.NewIDGen(counter, 10), bloom.New(1000, 0.01), now), store
}

func TestHashShortenerCodesAreUnique(t *testing.T) {
	// 3844 slots for 2000 URLs: many collisions.
	h := service.NewHashShortener(repository.MemoryCodeTable{}, 2, bloom.New(3000, 0.01))
	owner := map[string]string{}
	for i := 0; i < 2000; i++ {
		u := fmt.Sprint("https://example.com/", i)
		c := h.Shorten(u)
		if o, ok := owner[c]; ok {
			t.Fatalf("%s given to %s and %s", c, o, u)
		}
		owner[c] = u
		if h.Shorten(u) != c {
			t.Fatal("same URL must give same code")
		}
	}
}

func TestConcurrentShortenReturnsOneCode(t *testing.T) {
	s, _ := build(t, t.TempDir(), time.Now)
	var wg sync.WaitGroup
	codes := make([]string, 100)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, err := s.Shorten("https://example.com/same", "", 0)
			if err != nil {
				t.Error(err)
			}
			codes[i] = l.Code
		}()
	}
	wg.Wait()
	for _, c := range codes {
		if c != codes[0] {
			t.Fatalf("different codes for one URL: %s %s", c, codes[0])
		}
	}
}

func TestAliasExpiryAndValidation(t *testing.T) {
	now := time.Now()
	s, _ := build(t, t.TempDir(), func() time.Time { return now })
	if _, err := s.Shorten("javascript:alert(1)", "", 0); err != domain.ErrBadURL {
		t.Fatal("unsafe scheme accepted:", err)
	}
	if _, err := s.Resolve("docs"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
	if _, err := s.Shorten("https://example.com/a", "docs", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Shorten("https://example.com/b", "docs", 0); err != domain.ErrTaken {
		t.Fatal("alias overwritten:", err)
	}
	if l, err := s.Resolve("docs"); err != nil || l.LongURL != "https://example.com/a" {
		t.Fatal(l, err)
	}
	l, err := s.Shorten("https://example.com/tmp", "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	if _, err := s.Resolve(l.Code); err != domain.ErrExpired {
		t.Fatal("want expired, got", err)
	}
}

func TestRecoveryAfterTornWriteAndNoIDReuse(t *testing.T) {
	dir := t.TempDir()
	s, store := build(t, dir, time.Now)
	a, err := s.Shorten("https://example.com/a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.TearLogs(); err != nil {
		t.Fatal(err)
	}
	s2, _ := build(t, dir, time.Now)
	b, err := s2.Shorten("https://example.com/b", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.Code == b.Code {
		t.Fatal("ID reused after restart")
	}
	s3, _ := build(t, dir, time.Now)
	for _, l := range []domain.Link{a, b} {
		got, err := s3.Resolve(l.Code)
		if err != nil || got.LongURL != l.LongURL {
			t.Fatal("lost", l, err)
		}
	}
}

func TestReplicaServesReadsWhenPrimaryDown(t *testing.T) {
	dir := t.TempDir()
	s, store := build(t, dir, time.Now)
	if _, err := s.Shorten("https://example.com/a", "abc", 0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		store.SetPrimaryDown(i, true)
	}
	if l, err := store.Find("abc"); err != nil || l.LongURL != "https://example.com/a" {
		t.Fatal(err)
	}
	if _, err := s.Shorten("https://example.com/b", "", 0); err != domain.ErrUnavailable {
		t.Fatal(err)
	}
}
