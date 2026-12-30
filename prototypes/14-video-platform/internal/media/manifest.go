package media

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Adaptive bitrate streaming: the same video is stored at several qualities,
// each cut into segments with identical boundaries. A small text "manifest"
// lists them, and the PLAYER chooses which quality to fetch next. The server
// stays a plain file server, which is why CDNs can carry video. The format
// written here is a subset of HLS (.m3u8).

type Rendition struct {
	Name     string
	Height   int
	Kbps     int // advertised bandwidth
	Segments []Segment
}

type Segment struct {
	URI      string
	Duration float64
}

func MasterPlaylist(rs []Rendition) string {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%dx%d\n%s.m3u8\n", r.Kbps*1000, r.Height*16/9, r.Height, r.Name)
	}
	return b.String()
}

func MediaPlaylist(r Rendition) string {
	var b strings.Builder
	longest := 0.0
	for _, s := range r.Segments {
		longest = max(longest, s.Duration)
	}
	fmt.Fprintf(&b, "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:%d\n", int(longest+0.999))
	for _, s := range r.Segments {
		fmt.Fprintf(&b, "#EXTINF:%.3f,\n%s\n", s.Duration, s.URI)
	}
	b.WriteString("#EXT-X-ENDLIST\n")
	return b.String()
}

// ParseMaster is what a player does first.
func ParseMaster(text string) ([]Rendition, error) {
	var out []Rendition
	sc := bufio.NewScanner(strings.NewReader(text))
	pending := 0
	for sc.Scan() {
		line := sc.Text()
		if attrs, ok := strings.CutPrefix(line, "#EXT-X-STREAM-INF:"); ok {
			v, _, _ := strings.Cut(strings.TrimPrefix(attrs, "BANDWIDTH="), ",")
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("bad manifest line %q", line)
			}
			pending = n / 1000
		} else if name, ok := strings.CutSuffix(line, ".m3u8"); ok && pending > 0 {
			out = append(out, Rendition{Name: name, Kbps: pending})
			pending = 0
		}
	}
	return out, sc.Err()
}
