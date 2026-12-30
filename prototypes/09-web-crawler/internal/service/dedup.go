package service

// "Content seen?" in two layers. An exact SHA-256 catches mirrors, but one
// changed byte (a date, an advert) gives a completely different hash. SimHash
// catches those near copies. SHA-256 comes from crypto/*.

import (
	"crypto/sha256"
	"strings"

	"prototypes/09-web-crawler/internal/simhash"
)

type verdict int

const (
	unique verdict = iota
	exactDuplicate
	nearDuplicate
)

const nearBits = 3

// classify remembers the text if it is new. Callers hold c.mu.
func (c *Crawler) classify(text string) verdict {
	sum := sha256.Sum256([]byte(text))
	if c.Prints.HasExact(sum) {
		return exactDuplicate
	}
	// Very short texts have too few word triples for SimHash to mean anything.
	if len(strings.Fields(text)) >= 20 {
		fp := simhash.Of(text)
		if c.Prints.HasNear(fp, nearBits) {
			return nearDuplicate
		}
		c.Prints.AddNear(fp)
	}
	c.Prints.AddExact(sum)
	return unique
}
