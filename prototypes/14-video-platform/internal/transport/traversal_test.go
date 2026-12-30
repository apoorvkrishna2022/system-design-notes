package transport_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"prototypes/14-video-platform/internal/dag"
	"prototypes/14-video-platform/internal/media"
	"prototypes/14-video-platform/internal/presign"
	"prototypes/14-video-platform/internal/repository"
	"prototypes/14-video-platform/internal/service"
	"prototypes/14-video-platform/internal/transport"
)

// An encoded "../" must not let a viewer of one ready video read other blobs,
// such as another user's original upload.
func TestPlaybackCannotEscapeItsVideo(t *testing.T) {
	blobs := repository.Files{Dir: t.TempDir()}
	p := service.NewPlatform(repository.NewMemoryVideos(), blobs, repository.NewMemorySessions(),
		presign.Signer{Secret: []byte("k"), Now: time.Now},
		service.Pipeline{Blobs: blobs, SegFrames: 96, Scheduler: dag.Scheduler{Workers: 2, MaxAttempts: 1}}, 1<<20)
	file := media.Make(1, 360, 24, 24).Encode()
	for range 2 { // v1 gets published, v2 is only uploaded
		ticket, err := p.Create("x", len(file))
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Uploads.PutChunk(ticket.ID, 0, file, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.Process("v1"); err != nil {
		t.Fatal(err)
	}
	h := transport.Handler(p)
	for url, want := range map[string]int{
		"/videos/v1/master.m3u8":                      200,
		"/videos/v1/..%2F..%2Fuploads%2Fv2%2Fchunk-0": 404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != want {
			t.Errorf("GET %s = %d, want %d", url, w.Code, want)
		}
	}
}
