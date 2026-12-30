package repository

// Finding "any fingerprint within 3 bits" without comparing against billions
// uses the pigeonhole principle: cut 64 bits into 4 bands; 3 differing bits
// cannot touch all 4, so some band matches exactly and can be looked up. This
// only holds for distances up to 3. Not locked: the crawler serialises access.

import "prototypes/09-web-crawler/internal/simhash"

// Fingerprints implements FingerprintRepository in memory.
type Fingerprints struct {
	exact map[[32]byte]bool
	bands [4]map[uint16][]uint64
	fps   []uint64
}

func NewFingerprints() *Fingerprints {
	f := &Fingerprints{exact: map[[32]byte]bool{}}
	for i := range f.bands {
		f.bands[i] = map[uint16][]uint64{}
	}
	return f
}

func (f *Fingerprints) HasExact(sum [32]byte) bool { return f.exact[sum] }
func (f *Fingerprints) AddExact(sum [32]byte)      { f.exact[sum] = true }

func (f *Fingerprints) HasNear(fp uint64, maxDistance int) bool {
	for i := range f.bands {
		for _, other := range f.bands[i][uint16(fp>>(16*i))] {
			if simhash.Distance(fp, other) <= maxDistance {
				return true
			}
		}
	}
	return false
}

func (f *Fingerprints) AddNear(fp uint64) {
	f.fps = append(f.fps, fp)
	for i := range f.bands {
		k := uint16(fp >> (16 * i))
		f.bands[i][k] = append(f.bands[i][k], fp)
	}
}

func (f *Fingerprints) All() (sums [][32]byte, fps []uint64) {
	for s := range f.exact {
		sums = append(sums, s)
	}
	return sums, f.fps
}
