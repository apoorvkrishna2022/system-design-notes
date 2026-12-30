// Package geohash is the small encoder used for the "random nearby person"
// channels.
package geohash

import "math"

// Encode interleaves longitude and latitude halving decisions into base32
// text (see the chapter 16 prototype for a fully commented version).
func Encode(lat, lon float64, precision int) string {
	const alphabet = "0123456789bcdefghjkmnpqrstuvwxyz"
	r := [2][2]float64{{-180, 180}, {-90, 90}}
	v := [2]float64{lon, lat}
	out, ch := []byte{}, 0
	for bit := 0; len(out) < precision; bit++ {
		axis := bit % 2
		mid := (r[axis][0] + r[axis][1]) / 2
		ch <<= 1
		if v[axis] >= mid {
			ch, r[axis][0] = ch|1, mid
		} else {
			r[axis][1] = mid
		}
		if bit%5 == 4 {
			out, ch = append(out, alphabet[ch]), 0
		}
	}
	return string(out)
}

// Cells returns the cell around a point plus its 8 neighbours.
func Cells(lat, lon float64, precision int) []string {
	lonBits := (5*precision + 1) / 2
	w := 360 / math.Pow(2, float64(lonBits))
	h := 180 / math.Pow(2, float64(5*precision-lonBits))
	seen := map[string]bool{}
	var out []string
	for dy := -1.0; dy <= 1; dy++ {
		for dx := -1.0; dx <= 1; dx++ {
			la := math.Max(-90, math.Min(90, lat+dy*h))
			lo := math.Mod(lon+dx*w+540, 360) - 180
			if c := Encode(la, lo, precision); !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}
