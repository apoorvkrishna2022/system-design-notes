// Package polyline implements the "encoded polyline" text format that map APIs
// use to send a path compactly: each coordinate is scaled by 1e5, stored as
// the difference from the previous one, zigzag mapped, and written as 5-bit
// chunks shifted into printable ASCII.
package polyline

import (
	"math"
	"strings"

	"prototypes/18-maps-navigation/internal/domain"
)

func Encode(path []domain.Point) string {
	var b strings.Builder
	var prevLat, prevLon int64
	write := func(d int64) {
		u := uint64(d << 1)
		if d < 0 {
			u = ^u
		}
		for u >= 0x20 {
			b.WriteByte(byte(u&0x1f|0x20) + 63)
			u >>= 5
		}
		b.WriteByte(byte(u) + 63)
	}
	for _, p := range path {
		lat, lon := int64(math.Round(p.Lat*1e5)), int64(math.Round(p.Lon*1e5))
		write(lat - prevLat)
		write(lon - prevLon)
		prevLat, prevLon = lat, lon
	}
	return b.String()
}
