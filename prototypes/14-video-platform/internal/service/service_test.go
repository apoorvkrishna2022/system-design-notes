package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"prototypes/14-video-platform/internal/dag"
	"prototypes/14-video-platform/internal/domain"
	"prototypes/14-video-platform/internal/media"
	"prototypes/14-video-platform/internal/presign"
	"prototypes/14-video-platform/internal/repository"
)

const chunk = 4 << 10

func platform(t *testing.T) *Platform {
	blobs := repository.Files{Dir: t.TempDir()}
	return NewPlatform(repository.NewMemoryVideos(), blobs, &repository.BlobSessions{Blobs: blobs},
		presign.Signer{Secret: []byte("test"), Now: time.Now},
		Pipeline{Blobs: blobs, SegFrames: 96, Scheduler: dag.Scheduler{Workers: 4, MaxAttempts: 2,
			Permanent: func(err error) bool { return errors.Is(err, domain.ErrMalformed) }}}, chunk)
}

func upload(t *testing.T, p *Platform, file []byte) string {
	t.Helper()
	tk, err := p.Create("t", len(file))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := tk.Chunks - 1; i >= 0; i-- { // any order, in parallel
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.Uploads.PutChunk(tk.ID, i, file[i*chunk:min((i+1)*chunk, len(file))], ""); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	return tk.ID
}

func TestResumeChecksumAndIncomplete(t *testing.T) {
	p := platform(t)
	u := p.Uploads
	if _, err := u.Start("x", 10, 4); err != nil {
		t.Fatal(err)
	}
	if err := u.PutChunk("x", 1, []byte("4567"), "deadbeef"); !errors.Is(err, domain.ErrChunk) {
		t.Fatal("bad checksum accepted")
	}
	u.PutChunk("x", 1, []byte("4567"), "")
	restarted := Uploads{Sessions: &repository.BlobSessions{Blobs: p.Blobs}, Blobs: p.Blobs}
	s, err := restarted.Status("x")
	if err != nil || len(s.Missing()) != 2 {
		t.Fatal(s.Missing(), err)
	}
	if _, err := restarted.Assemble("x"); err == nil {
		t.Fatal("assembled an incomplete file")
	}
	restarted.PutChunk("x", 2, []byte("89"), "")
	restarted.PutChunk("x", 0, []byte("0123"), "")
	got, err := restarted.Assemble("x")
	if err != nil || string(got) != "0123456789" {
		t.Fatal(string(got), err)
	}
}

func TestEndToEndAndDuplicateEvents(t *testing.T) {
	p := platform(t)
	id := upload(t, p, media.Make(8, 720, 24, 48).Encode())
	if _, err := p.Playback(id + "/master.m3u8"); err == nil {
		t.Fatal("served before processing")
	}
	// Many "upload complete" events at once: exactly one may win.
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := p.Process(id)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		} else if !errors.Is(err, domain.ErrState) {
			t.Fatal(err)
		}
	}
	if won != 1 {
		t.Fatalf("processed %d times", won)
	}
	master, err := p.Playback(id + "/master.m3u8")
	if err != nil {
		t.Fatal(err)
	}
	rs, err := media.ParseMaster(string(master))
	if err != nil || len(rs) != 3 { // no 1080p upscale from a 720p source
		t.Fatal(rs, err)
	}
	seg, err := p.Playback(SegmentName(id, "360p", 0))
	if err != nil {
		t.Fatal(err)
	}
	if v, err := media.Decode(seg); err != nil || media.Undecodable([]media.Video{v}) != 0 {
		t.Fatal("segment not independently playable", err)
	}
}

func TestMalformedIsRejected(t *testing.T) {
	p := platform(t)
	id := upload(t, p, []byte("not a video at all"))
	rep, err := p.Process(id)
	if !errors.Is(err, domain.ErrMalformed) || rep.Attempts != 0 {
		t.Fatal(rep, err)
	}
	if v, _ := p.Video(id); v.Status != domain.Failed {
		t.Fatal(v.Status)
	}
}

func TestAdaptiveBeatsFixedOnBadNetwork(t *testing.T) {
	rs := []media.Rendition{{Name: "360p", Kbps: 800}, {Name: "1080p", Kbps: 5000}}
	net := Network{{Seconds: 10, Kbps: 8000}, {Seconds: 100, Kbps: 1000}}
	fixed, adaptive := Play(rs, 20, 4, net, Fixed(1)), Play(rs, 20, 4, net, Adaptive)
	if adaptive.Rebuffer >= fixed.Rebuffer {
		t.Fatalf("adaptive %.1f fixed %.1f", adaptive.Rebuffer, fixed.Rebuffer)
	}
}

func TestHybridDeliveryIsCheaper(t *testing.T) {
	all := Simulate(50_000, 10_000, 10_000, 500)
	hybrid := Simulate(50_000, 10_000, 500, 500)
	if hybrid.DailyUSD >= all.DailyUSD || hybrid.OriginViews == 0 {
		t.Fatal("hybrid should be cheaper under these assumptions")
	}
}
