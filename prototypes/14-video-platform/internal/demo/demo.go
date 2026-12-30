// Package demo is the narrated scenarios.
package demo

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"prototypes/14-video-platform/internal/media"
	"prototypes/14-video-platform/internal/repository"
	"prototypes/14-video-platform/internal/service"
)

func section(t string) { fmt.Printf("\n=== %s ===\n", t) }

func put(url string, body []byte) int {
	req, err := http.NewRequest("PUT", url, bytes.NewReader(body))
	if err != nil {
		return 0
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

// send uploads the listed chunks, 4 at a time.
func send(url string, file []byte, size int, chunks []int) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for _, n := range chunks {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			put(fmt.Sprintf("%s&chunk=%d", url, n), file[n*size:min((n+1)*size, len(file))])
			<-slots
		}()
	}
	wg.Wait()
}

func Run(p *service.Platform, h http.Handler) error {
	srv := httptest.NewServer(h)
	defer srv.Close()

	section("1. Pre-signed, chunked, resumable upload")
	file := media.Make(20, 1080, 24, 48).Encode() // 20 s of "1080p"
	t, err := p.Create("Cat learns Go", len(file))
	if err != nil {
		return err
	}
	url := srv.URL + t.UploadURL
	fmt.Printf("video %s: %d bytes in %d chunks of %d KB\n", t.ID, len(file), t.Chunks, t.ChunkSize>>10)
	fmt.Println("tampered URL (size limit raised) -> HTTP", put(strings.Replace(url, "max=", "max=9", 1)+"&chunk=0", file[:t.ChunkSize]))
	var first []int
	for i := 0; i < t.Chunks*6/10; i++ {
		first = append(first, i)
	}
	send(url, file, t.ChunkSize, first)
	s, err := p.Uploads.Status(t.ID)
	if err != nil {
		return err
	}
	fmt.Printf("connection drops after %d chunks; client asks what is missing: %v\n", len(first), s.Missing())
	_, err = p.Process(t.ID)
	fmt.Println("completing now is refused:", err)

	// An API server restart: which session store still remembers the upload?
	for _, c := range []struct {
		name string
		repo repository.SessionRepository
	}{{"in-memory sessions", repository.NewMemorySessions()}, {"persisted sessions", &repository.BlobSessions{Blobs: p.Blobs}}} {
		after := service.Uploads{Sessions: c.repo, Blobs: p.Blobs} // a fresh process
		if got, err := after.Status(t.ID); err != nil {
			fmt.Printf("after a restart, %s: %v (client must start over)\n", c.name, err)
		} else {
			fmt.Printf("after a restart, %s: %d chunks still missing\n", c.name, len(got.Missing()))
		}
	}
	missing := s.Missing()
	send(url, file, t.ChunkSize, missing)
	fmt.Printf("resumed: sent only %d chunks instead of %d\n", len(missing), t.Chunks)

	section("2. Splitting: naive cuts vs GOP-aligned cuts")
	v, err := media.Decode(file)
	if err != nil {
		return err
	}
	naive, aligned := media.SplitNaive(v, 100), media.SplitGOP(v, 96)
	fmt.Printf("cut every 100 frames: %d segments, %d frames cannot be decoded (their I-frame is elsewhere)\n", len(naive), media.Undecodable(naive))
	fmt.Printf("cut at GOP borders:   %d segments, %d frames cannot be decoded\n", len(aligned), media.Undecodable(aligned))

	section("3. Transcoding DAG: parallel workers, retries with backoff")
	tasks, err := p.Pipeline.Build("bench", file)
	if err != nil {
		return err
	}
	one := p.Pipeline.Scheduler
	one.Workers = 1
	slow, err := one.Run(tasks)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	p.Pipeline.Scheduler.Fault = func(task string, attempt int) error {
		if attempt == 1 && (task == "encode/720p/seg1" || task == "encode/1080p/seg3") || attempt <= 2 && task == "audio" {
			mu.Lock()
			defer mu.Unlock()
			fmt.Printf("  worker crash on %-18s attempt %d -> retry\n", task, attempt)
			return errors.New("worker crashed")
		}
		return nil
	}
	fast, err := p.Process(t.ID)
	p.Pipeline.Scheduler.Fault = nil
	if err != nil {
		return err
	}
	fmt.Printf("%d tasks: 1 worker %v | 8 workers %v (%.1fx faster, max %d in parallel)\n",
		slow.Done, slow.Took.Round(time.Millisecond), fast.Took.Round(time.Millisecond), float64(slow.Took)/float64(fast.Took), fast.MaxParallel)
	fmt.Printf("%d attempts for %d tasks (%d retries, finished tasks were not redone); last task: %s\n",
		fast.Attempts, fast.Done, fast.Retries, fast.Order[len(fast.Order)-1])
	meta, err := p.Video(t.ID)
	if err != nil {
		return err
	}
	fmt.Println("completion event handled -> metadata status:", meta.Status)
	_, err = p.Process(t.ID)
	fmt.Println("duplicate 'upload complete' event:", err)

	bad, err := p.Create("broken file", 1000)
	if err != nil {
		return err
	}
	send(srv.URL+bad.UploadURL, make([]byte, 1000), bad.ChunkSize, []int{0})
	rep, perr := p.Process(bad.ID)
	meta, _ = p.Video(bad.ID)
	fmt.Printf("malformed upload: status=%s, %d tasks scheduled (%v)\n", meta.Status, rep.Attempts, perr)

	section("4. Adaptive bitrate: the manifest and the player")
	master, err := p.Playback(t.ID + "/master.m3u8")
	if err != nil {
		return err
	}
	fmt.Print(string(master))
	rs, err := media.ParseMaster(string(master))
	if err != nil {
		return err
	}
	// Good wifi, then the viewer enters a tunnel, then recovers.
	net := service.Network{{Seconds: 20, Kbps: 9000}, {Seconds: 40, Kbps: 1200}, {Seconds: 60, Kbps: 4000}}
	for _, c := range []struct {
		name string
		abr  service.ABR
	}{{"always 1080p", service.Fixed(3)}, {"adaptive", service.Adaptive}} {
		r := service.Play(rs, 30, 4, net, c.abr)
		fmt.Printf("%-13s startup %.1fs  rebuffering %5.1fs in %2d stalls  avg %4.0f kbps  %d switches\n",
			c.name, r.Startup, r.Rebuffer, r.Stalls, r.AvgKbps, r.Switches)
		if c.name == "adaptive" {
			fmt.Println("  quality per segment:", strings.ReplaceAll(strings.Join(r.Picks, " "), "p", ""))
		}
	}

	total, low := 0, 0
	for _, r := range rs {
		for i := 0; ; i++ {
			seg, err := p.Playback(service.SegmentName(t.ID, r.Name, i))
			if err != nil {
				break
			}
			total += len(seg)
			if r.Name == "360p" {
				low += len(seg)
			}
		}
	}
	fmt.Printf("storage: the full ladder is %d bytes; 360p alone is %d (%.0f%%), why rarely watched videos\n"+
		"are worth encoding on demand (not implemented here)\n", total, low, 100*float64(low)/float64(total))

	section("5. Delivery cost: CDN for everything vs CDN only for popular videos")
	fmt.Printf("chapter's figure: 5M users x 5 videos x 0.3 GB x $0.02 = $%.0f/day\n", service.DailyViews*service.ViewGB*service.CDNPerGB)
	const catalogue = 100_000
	fmt.Printf("catalogue %d titles, Zipf popularity, origin bandwidth ASSUMED $%.3f/GB\n", catalogue, service.OriginPerGB)
	for _, pct := range []int{100, 20, 5, 1, 0} {
		titles := pct * catalogue / 100
		d := service.Simulate(300_000, catalogue, titles, min(titles, 2000))
		hit := 0.0
		if d.CDNViews > 0 {
			hit = 100 * float64(d.EdgeHits) / float64(d.CDNViews)
		}
		fmt.Printf("  top %3d%% on CDN: %5.1f%% of views use CDN, edge LRU hit ratio %4.1f%%, $%7.0f/day\n",
			pct, float64(d.CDNViews)/3000, hit, d.DailyUSD)
	}
	fmt.Println("cheapest is not automatically best: origin-served viewers are farther away (higher latency),\n" +
		"and the origin must be provisioned for that traffic.")
	return nil
}
