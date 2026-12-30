package media

import (
	"errors"
	"testing"

	"prototypes/14-video-platform/internal/domain"
)

func TestGOPSplitKeepsEverySegmentDecodable(t *testing.T) {
	v := Make(10, 720, 24, 48)
	segs := SplitGOP(v, 96)
	total := 0
	for _, s := range segs {
		total += len(s.Frames)
		if _, err := Decode(s.Encode()); err != nil {
			t.Fatal(err)
		}
	}
	if Undecodable(segs) != 0 || total != len(v.Frames) {
		t.Fatal("GOP split lost or broke frames")
	}
	if Undecodable(SplitNaive(v, 100)) == 0 {
		t.Fatal("naive split should break frames")
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	good := Make(1, 360, 24, 24).Encode()
	for _, b := range [][]byte{nil, []byte("hello world"), good[:len(good)-1]} {
		if _, err := Decode(b); !errors.Is(err, domain.ErrMalformed) {
			t.Fatalf("accepted %d bytes: %v", len(b), err)
		}
	}
}

func TestManifestRoundTrip(t *testing.T) {
	rs, err := ParseMaster(MasterPlaylist([]Rendition{{Name: "360p", Height: 360, Kbps: 800}, {Name: "720p", Height: 720, Kbps: 2800}}))
	if err != nil || len(rs) != 2 || rs[1].Name != "720p" || rs[1].Kbps != 2800 {
		t.Fatal(rs, err)
	}
}
