package demo

// Synthetic search traffic. Real query popularity is very skewed: a few queries
// are typed constantly and most almost never (Zipf's law).

import (
	"math/rand/v2"
	"strings"
	"time"

	"prototypes/13-search-autocomplete/internal/service"
)

var popular = []string{"twitter", "twitch", "twilight", "twin peaks", "tweet deck", "two sum",
	"translate", "toys", "tree", "try", "true story", "train tickets", "weather", "world cup",
	"wish list", "how to tie a tie", "how to cook rice", "python tutorial", "pizza near me"}

var words = strings.Fields(`apple best buy car cheap class code coffee data deal design find free
game good guide home hotel how jobs learn list map movie music near new news online phone
photo plan price recipe review sale school shoes shop show store study system team test
ticket time tips tool top travel tutorial video water way what when where why work`)

// Generate records n searches spread over the week before now.
func Generate(c *service.Collector, n int, now time.Time, seed uint64) error {
	r := rand.New(rand.NewPCG(seed, 99))
	queries := append([]string{}, popular...)
	for _, a := range words {
		for _, b := range words {
			queries = append(queries, a+" "+b)
		}
	}
	zipf := rand.NewZipf(r, 1.1, 4, uint64(len(queries)-1))
	for range n {
		at := now.Add(-time.Duration(r.Int64N(int64(7 * 24 * time.Hour))))
		if err := c.Record(queries[zipf.Uint64()], at); err != nil {
			return err
		}
	}
	return nil
}
