package service

import (
	"fmt"
	"sync"
	"time"

	"prototypes/14-video-platform/internal/dag"
	"prototypes/14-video-platform/internal/media"
	"prototypes/14-video-platform/internal/repository"
)

// Pipeline is the processing graph for one upload:
//
//	inspect -> split -> encode(segment x rendition) -> package
//	    |------> audio --------------------------------^
//	    \------> thumbnail ----------------------------^
type Pipeline struct {
	Blobs     repository.BlobRepository
	Scheduler dag.Scheduler
	PerFrame  time.Duration // simulated encode cost of one 360p frame
	SegFrames int
}

// The bitrate ladder. Renditions above the source height are skipped:
// upscaling costs money and adds no detail.
var ladder = []struct {
	name         string
	height, kbps int
}{{"360p", 360, 800}, {"480p", 480, 1400}, {"720p", 720, 2800}, {"1080p", 1080, 5000}}

// Build is the "preprocessor": it validates the input, splits it on GOP
// borders into temporary storage (so retries need not split again) and emits
// the task graph.
func (p Pipeline) Build(videoID string, original []byte) ([]dag.Task, error) {
	v, err := media.Decode(original)
	if err != nil {
		return nil, err // malformed: reject before spending any workers
	}
	segs := media.SplitGOP(v, p.SegFrames)
	tmp := func(i int) string { return fmt.Sprintf("tmp/%s/gop-%d", videoID, i) }
	for i, s := range segs {
		if err := p.Blobs.Put(tmp(i), s.Encode()); err != nil {
			return nil, err
		}
	}
	out := "video/" + videoID + "/"

	var renditions []media.Rendition
	var tasks []dag.Task
	var all []string
	var mu sync.Mutex
	add := func(t dag.Task) { tasks = append(tasks, t); all = append(all, t.Name) }
	for _, r := range ladder {
		if r.height > v.Height {
			continue
		}
		ri := len(renditions)
		renditions = append(renditions, media.Rendition{Name: r.name, Height: r.height, Kbps: r.kbps, Segments: make([]media.Segment, len(segs))})
		for i := range segs {
			// Lower qualities and earlier segments first: the video becomes
			// watchable sooner.
			add(dag.Task{Name: fmt.Sprintf("encode/%s/seg%d", r.name, i), Priority: 100 - ri*10 - i, Run: func() error {
				raw, err := p.Blobs.Get(tmp(i))
				if err != nil {
					return err
				}
				src, err := media.Decode(raw)
				if err != nil {
					return err
				}
				uri := fmt.Sprintf("%s/seg%d.ts", r.name, i)
				if err := p.Blobs.Put(out+uri, media.Transcode(src, r.height, r.kbps, p.PerFrame).Encode()); err != nil {
					return err
				}
				mu.Lock()
				defer mu.Unlock()
				renditions[ri].Segments[i] = media.Segment{URI: uri, Duration: src.Seconds()}
				return nil
			}})
		}
	}
	add(dag.Task{Name: "thumbnail", Priority: 50, Run: func() error {
		return p.Blobs.Put(out+"thumb.bin", v.Frames[0].Payload[:min(64, len(v.Frames[0].Payload))])
	}})
	add(dag.Task{Name: "audio", Priority: 50, Run: func() error {
		return p.Blobs.Put(out+"audio.aac", []byte("simulated audio track"))
	}})
	deps := append([]string(nil), all...)
	add(dag.Task{Name: "package", Deps: deps, Run: func() error {
		for _, r := range renditions {
			if err := p.Blobs.Put(out+r.Name+".m3u8", []byte(media.MediaPlaylist(r))); err != nil {
				return err
			}
		}
		return p.Blobs.Put(out+"master.m3u8", []byte(media.MasterPlaylist(renditions)))
	}})
	return tasks, nil
}
