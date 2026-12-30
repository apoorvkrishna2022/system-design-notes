package service

import (
	"math"
	"math/rand/v2"
	"sort"

	"prototypes/14-video-platform/internal/lru"
)

// Cost model for delivery. Popularity is heavily skewed: a few titles get most
// views and a "long tail" is rarely watched (Zipf's law: the video of rank r
// gets traffic proportional to 1/r^s).

type zipf struct{ cdf []float64 }

func newZipf(n int, s float64) zipf {
	cdf := make([]float64, n)
	sum := 0.0
	for i := range cdf {
		sum += 1 / math.Pow(float64(i+1), s)
		cdf[i] = sum
	}
	for i := range cdf {
		cdf[i] /= sum
	}
	return zipf{cdf}
}

// sample inverts the cumulative distribution with a binary search.
func (z zipf) sample(r *rand.Rand) int {
	return min(sort.SearchFloat64s(z.cdf, r.Float64()), len(z.cdf)-1)
}

const (
	ViewGB         = 0.3     // chapter: average video size
	DailyViews     = 5e6 * 5 // chapter: 5M DAU watching 5 videos
	CDNPerGB       = 0.02    // chapter: CloudFront price
	OriginPerGB    = 0.005   // ASSUMPTION: bandwidth from your own servers
	EdgeStorePerGB = 0.02    // ASSUMPTION: monthly cost to keep 1 GB on the CDN
)

type Delivery struct {
	CDNViews, OriginViews int
	EdgeHits              int
	DailyUSD              float64
}

// Simulate replays views. Only the cdnTitles most popular videos (ids
// 0..cdnTitles-1) are served via CDN; the edge holds edgeSlots of them.
func Simulate(views, catalogue, cdnTitles, edgeSlots int) Delivery {
	z := newZipf(catalogue, 1.0)
	r := rand.New(rand.NewPCG(1, 2))
	edge := lru.New(edgeSlots)
	var d Delivery
	for i := 0; i < views; i++ {
		if v := z.sample(r); v < cdnTitles {
			d.CDNViews++
			if edge.Touch(v) {
				d.EdgeHits++
			}
		} else {
			d.OriginViews++
		}
	}
	share := float64(d.CDNViews) / float64(views)
	d.DailyUSD = DailyViews*ViewGB*(share*CDNPerGB+(1-share)*OriginPerGB) +
		float64(cdnTitles)*ViewGB*EdgeStorePerGB/30
	return d
}
