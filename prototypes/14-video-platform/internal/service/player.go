package service

import "prototypes/14-video-platform/internal/media"

// A player simulation in virtual time (no sleeping): download a segment at the
// current network speed while the buffered video drains. If the buffer runs
// dry, the viewer sees a spinner ("rebuffering").

// Network is a sequence of phases; the last speed lasts forever.
type Network []struct {
	Seconds float64
	Kbps    float64
}

// after returns how long it takes to download kbits starting at time t.
func (n Network) after(t, kbits float64) float64 {
	start := t
	for {
		acc, speed, left := 0.0, n[len(n)-1].Kbps, -1.0
		for _, p := range n {
			acc += p.Seconds
			if t < acc {
				speed, left = p.Kbps, acc-t
				break
			}
		}
		if left < 0 || kbits <= speed*left { // last phase, or finishes within it
			return t + kbits/speed - start
		}
		kbits -= speed * left
		t = acc
	}
}

// ABR picks the rendition index for the next segment.
type ABR func(rs []media.Rendition, buffer, estimateKbps float64) int

// Fixed always requests the same quality (no adaptation).
func Fixed(i int) ABR {
	return func(rs []media.Rendition, _, _ float64) int { return min(i, len(rs)-1) }
}

// Adaptive picks the highest bitrate that fits 80% of measured throughput, and
// drops to the lowest when the buffer is nearly empty.
func Adaptive(rs []media.Rendition, buffer, estimate float64) int {
	if buffer <= 4 {
		return 0
	}
	best := 0
	for i, r := range rs {
		if float64(r.Kbps) <= 0.8*estimate {
			best = i
		}
	}
	return best
}

type Playback struct {
	Startup, Rebuffer float64 // seconds
	Stalls, Switches  int
	AvgKbps           float64
	Picks             []string
}

// Play streams `segments` segments of segSeconds each.
func Play(rs []media.Rendition, segments int, segSeconds float64, net Network, abr ABR) Playback {
	var p Playback
	t, buffer, estimate, last := 0.0, 0.0, 0.0, -1
	const maxBuffer = 12.0
	for s := 0; s < segments; s++ {
		q := abr(rs, buffer, estimate)
		kbits := float64(rs[q].Kbps) * segSeconds
		d := net.after(t, kbits)
		t += d
		switch {
		case s == 0:
			p.Startup = d
		case d > buffer:
			p.Rebuffer += d - buffer
			p.Stalls++
			buffer = 0
		default:
			buffer -= d
		}
		buffer += segSeconds
		if buffer > maxBuffer { // buffer full: wait before fetching more
			t += buffer - maxBuffer
			buffer = maxBuffer
		}
		// Exponentially weighted moving average of throughput: follows changes
		// without jumping on every noisy sample.
		if sample := kbits / d; estimate == 0 {
			estimate = sample
		} else {
			estimate = 0.6*estimate + 0.4*sample
		}
		if last >= 0 && q != last {
			p.Switches++
		}
		last = q
		p.AvgKbps += float64(rs[q].Kbps) / float64(segments)
		p.Picks = append(p.Picks, rs[q].Name)
	}
	return p
}
