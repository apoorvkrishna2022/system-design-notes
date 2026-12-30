// Package geohash: a geohash turns a 2D position into a 1D string. It repeatedly halves the
// longitude range and then the latitude range, writing one bit per halving
// ("am I in the upper half?"). Bits alternate lon, lat, lon, lat... and every
// 5 bits become one base32 character. Cells sharing a prefix are nested inside
// the same bigger cell, which is why an ordinary B-tree can search them.
package geohash

import (
	"math"
	"prototypes/16-proximity-service/internal/domain"
)

const base32 = "0123456789bcdefghjkmnpqrstuvwxyz"

// Encode encodes p with the given number of characters.
func Encode(p domain.Point, precision int) string {
	latLo, latHi := -90.0, 90.0
	lonLo, lonHi := -180.0, 180.0
	out := make([]byte, 0, precision)
	ch, bits, even := 0, 0, true
	for len(out) < precision {
		if even { // even bit positions carry longitude
			mid := (lonLo + lonHi) / 2
			if p.Lon >= mid {
				ch, lonLo = ch<<1|1, mid
			} else {
				ch, lonHi = ch<<1, mid
			}
		} else {
			mid := (latLo + latHi) / 2
			if p.Lat >= mid {
				ch, latLo = ch<<1|1, mid
			} else {
				ch, latHi = ch<<1, mid
			}
		}
		even = !even
		if bits++; bits == 5 {
			out = append(out, base32[ch])
			ch, bits = 0, 0
		}
	}
	return string(out)
}

// Bounds decodes a hash back into the cell it names.
func Bounds(hash string) domain.Box {
	b := domain.Box{MinLat: -90, MaxLat: 90, MinLon: -180, MaxLon: 180}
	even := true
	for i := 0; i < len(hash); i++ {
		v := 0
		for v < 32 && base32[v] != hash[i] {
			v++
		}
		for mask := 16; mask > 0; mask >>= 1 {
			if even {
				mid := (b.MinLon + b.MaxLon) / 2
				if v&mask != 0 {
					b.MinLon = mid
				} else {
					b.MaxLon = mid
				}
			} else {
				mid := (b.MinLat + b.MaxLat) / 2
				if v&mask != 0 {
					b.MinLat = mid
				} else {
					b.MaxLat = mid
				}
			}
			even = !even
		}
	}
	return b
}

// Neighbors returns the cell plus its 8 surrounding cells (fewer at a pole).
// It works by stepping one cell width/height from the centre and re-encoding.
func Neighbors(hash string) []string {
	b := Bounds(hash)
	h, w := b.MaxLat-b.MinLat, b.MaxLon-b.MinLon
	c := domain.Point{Lat: (b.MinLat + b.MaxLat) / 2, Lon: (b.MinLon + b.MaxLon) / 2}
	out := []string{hash}
	seen := map[string]bool{hash: true}
	for dy := -1.0; dy <= 1; dy++ {
		for dx := -1.0; dx <= 1; dx++ {
			lat, lon := c.Lat+dy*h, c.Lon+dx*w
			if lat > 90 || lat < -90 {
				continue
			}
			if lon >= 180 { // longitude wraps around the globe
				lon -= 360
			} else if lon < -180 {
				lon += 360
			}
			if n := Encode(domain.Point{Lat: lat, Lon: lon}, len(hash)); !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	return out
}

// cellSize returns the height and width in degrees of a cell at a precision.
func cellSize(precision int) (latDeg, lonDeg float64) {
	bits := 5 * precision
	lonBits := (bits + 1) / 2
	return 180 / math.Pow(2, float64(bits-lonBits)), 360 / math.Pow(2, float64(lonBits))
}

// PrecisionFor picks the longest hash whose cell is at least `radiusM` wide and
// tall at this latitude. That is the property that makes "my cell + 8
// neighbours" guaranteed to cover the whole search circle. 0 means even the
// biggest cell is too small (huge radius or near a pole): scan instead.
func PrecisionFor(center domain.Point, radiusM float64) int {
	dLat := radiusM / domain.MetersPerDeg
	worst := math.Abs(center.Lat) + dLat
	if worst >= 89.9 { // next to a pole the circle can span every longitude
		return 0
	}
	dLon := dLat / math.Cos(worst*math.Pi/180)
	for p := 9; p >= 1; p-- {
		h, w := cellSize(p)
		if h >= dLat && w >= dLon {
			return p
		}
	}
	return 0
}

// Cover returns the cells a radius query must read: the centre cell and its
// neighbours, or the empty prefix (the whole table) for a huge radius.
func Cover(c domain.Point, radiusM float64) []string {
	p := PrecisionFor(c, radiusM)
	if p == 0 {
		return []string{""}
	}
	return Neighbors(Encode(c, p))
}
