package demo

import (
	"fmt"
	"math/rand/v2"

	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/repository"
)

var cities = []struct {
	name   string
	c      domain.Point
	share  float64
	spread float64 // degrees
}{
	{"San Francisco", domain.Point{Lat: 37.7767, Lon: -122.4167}, 0.40, 0.04},
	{"Bengaluru", domain.Point{Lat: 12.9716, Lon: 77.5946}, 0.30, 0.08},
	{"London", domain.Point{Lat: 51.5007, Lon: -0.1246}, 0.20, 0.08},
}

var categories = []string{"restaurant", "hotel", "gas station", "cafe"}

// Seed creates n businesses: most packed into a few cities, the rest sprinkled
// over the planet, which is the uneven density that breaks a fixed grid.
func Seed(db repository.BusinessRepository, n int) {
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < n; i++ {
		p := domain.Point{Lat: r.Float64()*140 - 60, Lon: r.Float64()*360 - 180}
		roll, acc := r.Float64(), 0.0
		for _, c := range cities {
			if acc += c.share; roll < acc {
				p = domain.Point{Lat: c.c.Lat + r.NormFloat64()*c.spread, Lon: c.c.Lon + r.NormFloat64()*c.spread}
				break
			}
		}
		db.Upsert(domain.Business{Name: fmt.Sprintf("Biz #%d", i+1), Category: categories[r.IntN(len(categories))], Loc: p})
	}
}
