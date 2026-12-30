package search

// RRF (reciprocal rank fusion) merges ranked lists using only positions, so
// BM25 and cosine scores never have to be put on the same scale. A document
// earns 1/(60+rank) from each list it appears in.
func RRF(k int, lists ...[]Hit) []Hit {
	const c = 60
	merged := map[string]*Hit{}
	for _, list := range lists {
		for i, h := range list {
			if merged[h.Doc.ID] == nil {
				merged[h.Doc.ID] = &Hit{Doc: h.Doc}
			}
			merged[h.Doc.ID].Score += 1 / float64(c+i+1)
		}
	}
	out := make([]Hit, 0, len(merged))
	for _, h := range merged {
		out = append(out, *h)
	}
	return top(out, k)
}
